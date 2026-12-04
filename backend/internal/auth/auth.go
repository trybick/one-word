package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"time"
)

const (
	MagicLinkTTL        = 15 * time.Minute
	LinkRequestInterval = time.Minute
	LinkHourlyCap       = 5
	LinkHourlyWindow    = time.Hour
	IPBurst             = 5
	IPBurstWindow       = time.Minute
	SessionTTL          = 30 * 24 * time.Hour
)

var ErrInvalidEmail = errors.New("invalid email")

// NewToken returns a random URL-safe token and the hash that is stored in its place.
// The 256-bit input makes a plain SHA-256 sufficient; the database never sees the token.
func NewToken() (token string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, Hash(token), nil
}

func Hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// NormalizeEmail trims and lowercases s and requires it to be a bare address.
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || len(s) > 254 {
		return "", ErrInvalidEmail
	}
	return s, nil
}

// Mailbox returns the address with any +tag removed from the local part,
// so victim+1@example.com and victim@example.com share a rate-limit bucket.
func Mailbox(email string) string {
	local, domain, ok := strings.Cut(email, "@")
	if !ok {
		return email
	}
	if i := strings.IndexByte(local, '+'); i >= 0 {
		local = local[:i]
	}
	return local + "@" + domain
}
