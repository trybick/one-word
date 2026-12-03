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

	"github.com/oneword/backend/internal/email"
	"github.com/oneword/backend/internal/storage"
)

const maxBodyBytes = 16 << 10

type Server struct {
	store    *storage.Store
	sender   email.Sender
	linkBase *url.URL
	ips      ipLimiter
}

// NewServer returns a Server whose emailed links are linkBase plus a token query parameter.
func NewServer(store *storage.Store, sender email.Sender, linkBase *url.URL) *Server {
	return &Server{store: store, sender: sender, linkBase: linkBase}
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

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type ipLimiter struct {
	mu   sync.Mutex
	last map[string]time.Time
}

func (l *ipLimiter) allow(ip string, interval time.Duration) bool {
	if ip == "" {
		return false
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.last == nil {
		l.last = map[string]time.Time{}
	}
	if prev, ok := l.last[ip]; ok && now.Sub(prev) < interval {
		return false
	}
	l.last[ip] = now
	if len(l.last) > 4096 {
		for k, t := range l.last {
			if now.Sub(t) >= interval {
				delete(l.last, k)
			}
		}
	}
	return true
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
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
