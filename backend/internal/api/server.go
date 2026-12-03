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
	lim := &ipLimiter{hits: map[string][]time.Time{}}
	lim.start()
	return &Server{store: store, sender: sender, linkBase: linkBase, ips: lim}
}

func (s *Server) WithTrustedProxies(nets []*net.IPNet) *Server {
	s.trusted = nets
	return s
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
	chain := make([]net.IP, 0, 8)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for _, p := range strings.Split(xff, ",") {
			if ip := net.ParseIP(strings.TrimSpace(p)); ip != nil {
				chain = append(chain, ip)
			}
		}
	}
	if peer != nil {
		chain = append(chain, peer)
	}
	if len(chain) == 0 {
		return ""
	}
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

type ipLimiter struct {
	mu    sync.Mutex
	hits  map[string][]time.Time
	once  sync.Once
	stop  chan struct{}
	now   func() time.Time
	burst int
	win   time.Duration
}

func (l *ipLimiter) clock() time.Time {
	if l.now != nil {
		return l.now()
	}
	return time.Now()
}

func (l *ipLimiter) start() {
	if l.burst == 0 {
		l.burst = auth.IPBurst
	}
	if l.win == 0 {
		l.win = auth.IPBurstWindow
	}
	l.once.Do(func() {
		l.stop = make(chan struct{})
		t := time.NewTicker(l.win)
		go func() {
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

func (l *ipLimiter) sweep() {
	cutoff := l.clock().Add(-l.win)
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, times := range l.hits {
		keep := times[:0]
		for _, t := range times {
			if t.After(cutoff) {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(l.hits, k)
		} else {
			l.hits[k] = keep
		}
	}
}

func (l *ipLimiter) allow(ip string) bool {
	if ip == "" {
		return false
	}
	cutoff := l.clock().Add(-l.win)
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, t := range l.hits[ip] {
		if t.After(cutoff) {
			n++
		}
	}
	return n < l.burst
}

func (l *ipLimiter) record(ip string) {
	if ip == "" {
		return
	}
	now := l.clock()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hits == nil {
		l.hits = map[string][]time.Time{}
	}
	l.hits[ip] = append(l.hits[ip], now)
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "request too large")
		} else {
			writeError(w, http.StatusBadRequest, "invalid request body")
		}
		return false
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid request body")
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
