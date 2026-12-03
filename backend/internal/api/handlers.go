package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/oneword/backend/internal/auth"
	"github.com/oneword/backend/internal/storage"
)

const maxWordRunes = 64

func (s *Server) requireSession(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		u, err := s.store.SessionUser(r.Context(), auth.Hash(token))
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if err != nil {
			serverError(w, "session lookup", err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	}
}

func (s *Server) handleRequestLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if !decode(w, r, &req) {
		return
	}
	addr, err := auth.NormalizeEmail(req.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid email")
		return
	}

	if !s.ips.allow(clientIP(r), auth.LinkRequestInterval) {
		w.Header().Set("Retry-After", strconv.Itoa(int(auth.LinkRequestInterval.Seconds())))
		writeError(w, http.StatusTooManyRequests, "a link was requested recently, try again shortly")
		return
	}

	token, hash, err := auth.NewToken()
	if err != nil {
		serverError(w, "generate token", err)
		return
	}
	issued, err := s.store.IssueMagicToken(r.Context(), hash, addr, auth.Mailbox(addr), auth.LinkRequestInterval)
	if err != nil {
		serverError(w, "issue magic token", err)
		return
	}
	if !issued {
		w.Header().Set("Retry-After", strconv.Itoa(int(auth.LinkRequestInterval.Seconds())))
		writeError(w, http.StatusTooManyRequests, "a link was requested recently, try again shortly")
		return
	}

	link := *s.linkBase
	q := link.Query()
	q.Set("token", token)
	link.RawQuery = q.Encode()
	if err := s.sender.SendMagicLink(addr, link.String()); err != nil {
		serverError(w, "send magic link", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "check your email for a sign-in link"})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &req) {
		return
	}

	session, sessionHash, err := auth.NewToken()
	if err != nil {
		serverError(w, "generate session", err)
		return
	}
	u, err := s.store.Login(r.Context(), auth.Hash(req.Token), sessionHash, auth.MagicLinkTTL, auth.SessionTTL)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusBadRequest, "invalid or expired link")
		return
	}
	if err != nil {
		serverError(w, "login", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session_token": session, "user": u})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	token, _ := bearerToken(r)
	if err := s.store.DeleteSession(r.Context(), auth.Hash(token)); err != nil {
		serverError(w, "delete session", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"user": userFrom(r.Context())})
}

func (s *Server) handleRecordAttempt(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WordHanzi  string   `json:"word_hanzi"`
		WordPinyin string   `json:"word_pinyin"`
		Score      *float64 `json:"score"`
		Passed     bool     `json:"passed"`
	}
	if !decode(w, r, &req) {
		return
	}
	if !validWord(req.WordHanzi) || !validWord(req.WordPinyin) {
		writeError(w, http.StatusBadRequest, "word_hanzi and word_pinyin must be 1-64 characters")
		return
	}
	// JSON has no NaN; 1e400 unmarshals to +Inf, which fails the upper bound.
	if req.Score == nil || !(*req.Score >= 0 && *req.Score <= 1) {
		writeError(w, http.StatusBadRequest, "score is required and must be a number from 0 to 1")
		return
	}

	a, err := s.store.RecordAttempt(r.Context(), userFrom(r.Context()).ID, req.WordHanzi, req.WordPinyin, *req.Score, req.Passed)
	if err != nil {
		serverError(w, "record attempt", err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 && n <= 1000 {
		limit = n
	}
	attempts, err := s.store.ListAttempts(r.Context(), userFrom(r.Context()).ID, limit)
	if err != nil {
		serverError(w, "list attempts", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"attempts": attempts})
}

func validWord(s string) bool {
	n := utf8.RuneCountInString(s)
	return n > 0 && n <= maxWordRunes && !strings.ContainsRune(s, 0)
}
