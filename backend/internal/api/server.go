package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/oneword/backend/internal/auth"
	"github.com/oneword/backend/internal/email"
	"github.com/oneword/backend/internal/storage"
)

const maxBodyBytes = 16 << 10

type Server struct {
	store    *storage.Store
	sender   email.Sender
	linkBase *url.URL
	ips      *ipLimiter
	trusted  []*net.IPNet
}

// NewServer returns a Server whose emailed links are linkBase plus a token query parameter.
func NewServer(store *storage.Store, sender email.Sender, linkBase *url.URL) *Server {
	lim := &ipLimiter{hits: map[string][]ipHit{}}
	lim.start()
	return &Server{store: store, sender: sender, linkBase: linkBase, ips: lim}
}

func (s *Server) WithTrustedProxies(nets []*net.IPNet) *Server {
	s.trusted = nets
	return s
}

// Close stops the IP limiter ticker. It is safe to call more than once.
func (s *Server) Close() {
	if s != nil && s.ips != nil {
		s.ips.Close()
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /auth/request-link", s.handleRequestLink)
	mux.HandleFunc("POST /auth/verify", s.handleVerify)
	mux.HandleFunc("POST /auth/logout", s.requireSession(s.handleLogout))
	mux.HandleFunc("GET /api/me", s.requireSession(s.handleMe))
	mux.HandleFunc("POST /api/attempts", s.requireSession(s.handleRecordAttempt))
	mux.HandleFunc("GET /api/history", s.requireSession(s.handleHistory))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		mux.ServeHTTP(&jsonStatus{ResponseWriter: w}, r)
	})
}

// jsonStatus rewrites the mux's text/plain 404 and 405 bodies as JSON.
type jsonStatus struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *jsonStatus) WriteHeader(code int) {
	if w.wrote {
		return
	}
	w.wrote = true
	w.status = code
	if code == http.StatusNotFound || code == http.StatusMethodNotAllowed {
		msg := "not found"
		if code == http.StatusMethodNotAllowed {
			msg = "method not allowed"
		}
		writeError(w.ResponseWriter, code, msg)
		return
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *jsonStatus) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	if w.status == http.StatusNotFound || w.status == http.StatusMethodNotAllowed {
		return len(p), nil
	}
	return w.ResponseWriter.Write(p)
}

func (w *jsonStatus) Unwrap() http.ResponseWriter { return w.ResponseWriter }

type userKey struct{}

func userFrom(ctx context.Context) storage.User {
	return ctx.Value(userKey{}).(storage.User)
}

func bearerToken(r *http.Request) (string, bool) {
	typ, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	return token, ok && token != "" && strings.EqualFold(typ, "Bearer")
}

func clientIP(r *http.Request, trusted []*net.IPNet) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := net.ParseIP(host)
	if peer == nil {
		return ""
	}
	if !ipInNets(peer, trusted) {
		return maskIP(peer)
	}
	chain := make([]net.IP, 0, 8)
	for _, xff := range r.Header.Values("X-Forwarded-For") {
		for _, p := range strings.Split(xff, ",") {
			if ip := net.ParseIP(strings.TrimSpace(p)); ip != nil {
				chain = append(chain, ip)
			}
		}
	}
	chain = append(chain, peer)
	for i := len(chain) - 1; i >= 0; i-- {
		if !ipInNets(chain[i], trusted) {
			return maskIP(chain[i])
		}
	}
	return maskIP(chain[0])
}

func ipInNets(ip net.IP, nets []*net.IPNet) bool {
	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func maskIP(ip net.IP) string {
	if ip == nil {
		return ""
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	v6 := ip.To16()
	if v6 == nil {
		return ip.String()
	}
	masked := make(net.IP, 16)
	copy(masked, v6)
	for i := 8; i < 16; i++ {
		masked[i] = 0
	}
	return masked.String()
}

type ipHit struct {
	t  time.Time
	id uint64
}

type ipLimiter struct {
	mu        sync.Mutex
	hits      map[string][]ipHit
	once      sync.Once
	closeOnce sync.Once
	stop      chan struct{}
	wg        sync.WaitGroup
	seq       uint64
	now       func() time.Time
	burst     int
	win       time.Duration
}

func (l *ipLimiter) clock() time.Time {
	if l.now != nil {
		return l.now()
	}
	return time.Now()
}

func (l *ipLimiter) defaults() {
	if l.burst == 0 {
		l.burst = auth.IPBurst
	}
	if l.win == 0 {
		l.win = auth.IPBurstWindow
	}
	if l.hits == nil {
		l.hits = map[string][]ipHit{}
	}
}

func (l *ipLimiter) start() {
	l.defaults()
	l.once.Do(func() {
		l.stop = make(chan struct{})
		t := time.NewTicker(l.win)
		l.wg.Add(1)
		go func() {
			defer l.wg.Done()
			defer t.Stop()
			for {
				select {
				case <-l.stop:
					return
				case <-t.C:
					l.sweep()
				}
			}
		}()
	})
}

func (l *ipLimiter) Close() {
	l.start()
	l.closeOnce.Do(func() { close(l.stop) })
	l.wg.Wait()
}

func (l *ipLimiter) sweep() {
	cutoff := l.clock().Add(-l.win)
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, times := range l.hits {
		keep := times[:0]
		for _, h := range times {
			if h.t.After(cutoff) {
				keep = append(keep, h)
			}
		}
		if len(keep) == 0 {
			delete(l.hits, k)
		} else {
			l.hits[k] = keep
		}
	}
}

func (l *ipLimiter) inWindowLocked(ip string, cutoff time.Time) int {
	n := 0
	for _, h := range l.hits[ip] {
		if h.t.After(cutoff) {
			n++
		}
	}
	return n
}

// reserve atomically takes a burst slot. release undoes it if issuance fails.
// After a successful issue, do not call release — the slot stays counted.
func (l *ipLimiter) reserve(ip string) (release func(), ok bool) {
	if ip == "" {
		return nil, false
	}
	l.defaults()
	now := l.clock()
	cutoff := now.Add(-l.win)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.inWindowLocked(ip, cutoff) >= l.burst {
		return nil, false
	}
	l.seq++
	id := l.seq
	l.hits[ip] = append(l.hits[ip], ipHit{t: now, id: id})
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			hs := l.hits[ip]
			for i, h := range hs {
				if h.id == id {
					l.hits[ip] = append(hs[:i], hs[i+1:]...)
					if len(l.hits[ip]) == 0 {
						delete(l.hits, ip)
					}
					return
				}
			}
		})
	}, true
}

func bodyTooLarge(err error) bool {
	var tooBig *http.MaxBytesError
	return errors.As(err, &tooBig)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		if bodyTooLarge(err) {
			writeError(w, http.StatusRequestEntityTooLarge, "request too large")
		} else {
			writeError(w, http.StatusBadRequest, "invalid request body")
		}
		return false
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if bodyTooLarge(err) {
			writeError(w, http.StatusRequestEntityTooLarge, "request too large")
		} else {
			writeError(w, http.StatusBadRequest, "invalid request body")
		}
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Printf("encode response: %v", err)
		status, body = http.StatusInternalServerError, []byte(`{"error":"internal error"}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, what string, err error) {
	log.Printf("%s: %v", what, err)
	writeError(w, http.StatusInternalServerError, "internal error")
}
