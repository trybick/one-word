package auth

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewToken(t *testing.T) {
	token, hash, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 43 || strings.ContainsAny(token, "=+/") {
		t.Errorf("token %q should be 43 chars of unpadded URL-safe base64", token)
	}
	if !bytes.Equal(hash, Hash(token)) {
		t.Error("returned hash should be Hash(token)")
	}
	if bytes.Contains(hash, []byte(token)) {
		t.Error("hash must not contain the token")
	}

	other, _, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if other == token {
		t.Error("tokens should be unique")
	}
}

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Carol@Example.COM ")
	if err != nil || got != "carol@example.com" {
		t.Errorf("got %q, %v; want carol@example.com", got, err)
	}

	invalid := []string{
		"",
		"carol",
		"not an email; DROP",
		"Carol <carol@example.com>",
		"a@example.com, b@example.com",
		strings.Repeat("a", 250) + "@example.com",
	}
	for _, s := range invalid {
		if got, err := NormalizeEmail(s); err == nil {
			t.Errorf("NormalizeEmail(%q) = %q, want error", s, got)
		}
	}
}

func TestMailbox(t *testing.T) {
	if got := Mailbox("victim+1@example.com"); got != "victim@example.com" {
		t.Errorf("got %q", got)
	}
	if got := Mailbox("victim@example.com"); got != "victim@example.com" {
		t.Errorf("got %q", got)
	}
	if got := Mailbox("upgrade@example+tag.test"); got != "upgrade@example+tag.test" {
		t.Errorf("plus in the domain must stay: got %q", got)
	}
}
