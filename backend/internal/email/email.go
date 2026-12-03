package email

import "log"

// Sender delivers a magic link to an address.
type Sender interface {
	SendMagicLink(to, link string) error
}

// Dev writes links to the server log instead of sending mail. Local use only.
type Dev struct{}

func (Dev) SendMagicLink(to, link string) error {
	log.Printf("magic link for %s: %s", to, link)
	return nil
}
