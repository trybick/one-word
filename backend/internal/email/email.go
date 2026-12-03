package email

import (
	"fmt"
	"log"
)

// Sender sends magic link emails
type Sender interface {
	SendMagicLink(to, token string) error
}

// DevSender logs magic links to stdout for local development
type DevSender struct{}

func NewDevSender() *DevSender {
	return &DevSender{}
}

func (s *DevSender) SendMagicLink(to, token string) error {
	link := fmt.Sprintf("http://localhost:8080/auth/verify?token=%s", token)
	log.Printf("📧 Magic link for %s:\n   %s\n", to, link)
	return nil
}
