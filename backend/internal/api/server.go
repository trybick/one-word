package api

import (
	"log"
	"net/http"

	"github.com/oneword/backend/internal/email"
	"github.com/oneword/backend/internal/storage"
)

type Server struct {
	store       *storage.Store
	emailSender email.Sender
	jwtSecret   string
}

func NewServer(store *storage.Store, emailSender email.Sender, jwtSecret string) *Server {
	return &Server{
		store:       store,
		emailSender: emailSender,
		jwtSecret:   jwtSecret,
	}
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/health", s.handleHealth)
	
	mux.HandleFunc("/auth/request-link", s.handleRequestLink)
	mux.HandleFunc("/auth/verify", s.handleVerifyLink)
	
	mux.HandleFunc("/api/me", s.authMiddleware(s.handleGetMe))
	mux.HandleFunc("/api/attempts", s.authMiddleware(s.handleRecordAttempt))
	mux.HandleFunc("/api/history", s.authMiddleware(s.handleGetHistory))
	
	mux.HandleFunc("/api/score-pronunciation", s.authMiddleware(s.handleScorePronunciation))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) logRequest(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		handler.ServeHTTP(w, r)
	})
}
