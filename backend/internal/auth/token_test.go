package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateMagicToken(t *testing.T) {
	token1, err := GenerateMagicToken()
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	if len(token1) == 0 {
		t.Error("token should not be empty")
	}

	token2, err := GenerateMagicToken()
	if err != nil {
		t.Fatalf("failed to generate second token: %v", err)
	}

	if token1 == token2 {
		t.Error("tokens should be unique")
	}
}

func TestSessionTokenRoundtrip(t *testing.T) {
	secret := "test-secret-key"
	userID := "user-123"
	email := "test@example.com"

	token, err := GenerateSessionToken(userID, email, secret)
	if err != nil {
		t.Fatalf("failed to generate session token: %v", err)
	}

	claims, err := ValidateSessionToken(token, secret)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("expected user_id %s, got %s", userID, claims.UserID)
	}

	if claims.Email != email {
		t.Errorf("expected email %s, got %s", email, claims.Email)
	}

	if time.Until(claims.ExpiresAt.Time) > SessionLifetime {
		t.Error("token expiry is too far in the future")
	}
}

func TestValidateSessionToken_InvalidSecret(t *testing.T) {
	secret := "test-secret-key"
	wrongSecret := "wrong-secret-key"
	userID := "user-123"
	email := "test@example.com"

	token, err := GenerateSessionToken(userID, email, secret)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	_, err = ValidateSessionToken(token, wrongSecret)
	if err == nil {
		t.Error("expected validation to fail with wrong secret")
	}
}

func TestValidateSessionToken_ExpiredToken(t *testing.T) {
	secret := "test-secret-key"
	
	claims := SessionClaims{
		UserID: "user-123",
		Email:  "test@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	_, err = ValidateSessionToken(tokenString, secret)
	if err == nil {
		t.Error("expected validation to fail for expired token")
	}
}

func TestValidateSessionToken_MalformedToken(t *testing.T) {
	secret := "test-secret-key"
	
	_, err := ValidateSessionToken("not-a-valid-token", secret)
	if err == nil {
		t.Error("expected validation to fail for malformed token")
	}
}
