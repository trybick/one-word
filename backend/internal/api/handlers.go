package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/oneword/backend/internal/auth"
	"github.com/oneword/backend/internal/storage"
)

type RequestLinkRequest struct {
	Email string `json:"email"`
}

type RequestLinkResponse struct {
	Message string `json:"message"`
}

func (s *Server) handleRequestLink(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req RequestLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" {
		respondError(w, http.StatusBadRequest, "email is required")
		return
	}

	token, err := auth.GenerateMagicToken()
	if err != nil {
		log.Printf("failed to generate magic token: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	if err := s.store.CreateMagicToken(r.Context(), token, req.Email); err != nil {
		log.Printf("failed to store magic token: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create magic link")
		return
	}

	if err := s.emailSender.SendMagicLink(req.Email, token); err != nil {
		log.Printf("failed to send magic link: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to send email")
		return
	}

	respondJSON(w, http.StatusOK, RequestLinkResponse{
		Message: "Magic link sent to your email",
	})
}

type VerifyLinkRequest struct {
	Token string `json:"token"`
}

type VerifyLinkResponse struct {
	SessionToken string `json:"session_token"`
	User         User   `json:"user"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func (s *Server) handleVerifyLink(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req VerifyLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Token == "" {
		respondError(w, http.StatusBadRequest, "token is required")
		return
	}

	email, err := s.store.UseMagicToken(r.Context(), req.Token, auth.MagicTokenLifetime)
	if err != nil {
		if err == storage.ErrNotFound {
			respondError(w, http.StatusBadRequest, "invalid token")
			return
		}
		if err == storage.ErrTokenUsed {
			respondError(w, http.StatusBadRequest, "token already used")
			return
		}
		if err == storage.ErrTokenExpired {
			respondError(w, http.StatusBadRequest, "token expired")
			return
		}
		log.Printf("failed to use magic token: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to verify token")
		return
	}

	user, err := s.store.GetOrCreateUser(r.Context(), email)
	if err != nil {
		log.Printf("failed to get or create user: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create user session")
		return
	}

	sessionToken, err := auth.GenerateSessionToken(user.ID, user.Email, s.jwtSecret)
	if err != nil {
		log.Printf("failed to generate session token: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create session")
		return
	}

	respondJSON(w, http.StatusOK, VerifyLinkResponse{
		SessionToken: sessionToken,
		User: User{
			ID:    user.ID,
			Email: user.Email,
		},
	})
}

type GetMeResponse struct {
	User User `json:"user"`
}

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userID := getUserID(r.Context())
	user, err := s.store.GetUserByID(r.Context(), userID)
	if err != nil {
		if err == storage.ErrNotFound {
			respondError(w, http.StatusNotFound, "user not found")
			return
		}
		log.Printf("failed to get user: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch user")
		return
	}

	respondJSON(w, http.StatusOK, GetMeResponse{
		User: User{
			ID:    user.ID,
			Email: user.Email,
		},
	})
}

type RecordAttemptRequest struct {
	WordHanzi  string  `json:"word_hanzi"`
	WordPinyin string  `json:"word_pinyin"`
	Score      float64 `json:"score"`
	Passed     bool    `json:"passed"`
}

type RecordAttemptResponse struct {
	ID          string `json:"id"`
	AttemptedAt string `json:"attempted_at"`
}

func (s *Server) handleRecordAttempt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req RecordAttemptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.WordHanzi == "" || req.WordPinyin == "" {
		respondError(w, http.StatusBadRequest, "word_hanzi and word_pinyin are required")
		return
	}

	userID := getUserID(r.Context())
	attempt, err := s.store.RecordAttempt(r.Context(), userID, req.WordHanzi, req.WordPinyin, req.Score, req.Passed)
	if err != nil {
		log.Printf("failed to record attempt: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to record attempt")
		return
	}

	respondJSON(w, http.StatusCreated, RecordAttemptResponse{
		ID:          attempt.ID,
		AttemptedAt: attempt.AttemptedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

type HistoryItem struct {
	ID          string  `json:"id"`
	WordHanzi   string  `json:"word_hanzi"`
	WordPinyin  string  `json:"word_pinyin"`
	Score       float64 `json:"score"`
	Passed      bool    `json:"passed"`
	AttemptedAt string  `json:"attempted_at"`
}

type GetHistoryResponse struct {
	Attempts []HistoryItem `json:"attempts"`
}

func (s *Server) handleGetHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	limit := 100
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}

	userID := getUserID(r.Context())
	attempts, err := s.store.GetUserHistory(r.Context(), userID, limit)
	if err != nil {
		log.Printf("failed to get user history: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to fetch history")
		return
	}

	items := make([]HistoryItem, len(attempts))
	for i, a := range attempts {
		items[i] = HistoryItem{
			ID:          a.ID,
			WordHanzi:   a.WordHanzi,
			WordPinyin:  a.WordPinyin,
			Score:       a.Score,
			Passed:      a.Passed,
			AttemptedAt: a.AttemptedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	respondJSON(w, http.StatusOK, GetHistoryResponse{
		Attempts: items,
	})
}

// Placeholder for future pronunciation scorer proxy
// This is where you'd add:
// POST /api/score-pronunciation
// - Accept audio data and word info
// - Forward to cloud pronunciation API (keeping API key server-side)
// - Return scoring result
func (s *Server) handleScorePronunciation(w http.ResponseWriter, r *http.Request) {
	respondError(w, http.StatusNotImplemented, "pronunciation scoring not yet implemented")
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}
