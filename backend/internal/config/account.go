package config

import (
	"encoding/base64"
	"fmt"
	"net"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

type AuthConfig struct {
	Secret                string `json:",optional"`
	CodeTTL               time.Duration
	CodeAttempts          int
	SendCooldown          time.Duration
	SendsPerEmailHour     int
	SendsPerIP10Min       int
	SendsPerHour          int
	AttemptsPerEmail10Min int
	AttemptsPerIP10Min    int
	SessionTTL            time.Duration
	MinPasswordLength     int
	MaxPasswordLength     int
	HashConcurrency       int
}

type MailConfig struct {
	Mode     string
	Addr     string
	From     string `json:",optional"`
	Password string `json:",optional"`
	Timeout  time.Duration
}

type SchoolConfig struct {
	ID      string
	Name    string
	Enabled bool
}

var schoolID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// Only the API needs signing material and a mail transport. Migration does not.
func (c Config) ValidateAccount() error {
	seen := make(map[string]bool, len(c.Schools))
	for i, school := range c.Schools {
		if !schoolID.MatchString(school.ID) || seen[school.ID] || strings.TrimSpace(school.Name) == "" {
			return fmt.Errorf("Schools[%d] requires a unique valid ID and a non-empty name", i)
		}
		seen[school.ID] = true
	}
	a := c.Auth
	key, err := base64.StdEncoding.DecodeString(a.Secret)
	if err != nil || len(key) != 32 {
		return fmt.Errorf("AUTH_SECRET must be a base64-encoded 32-byte key")
	}
	if a.CodeTTL < time.Second || a.CodeTTL > 10*time.Minute || a.SessionTTL < time.Second || a.SessionTTL > 30*24*time.Hour ||
		a.SendCooldown < time.Second || a.CodeAttempts < 1 || a.CodeAttempts > 10 ||
		a.SendsPerEmailHour < 1 || a.SendsPerIP10Min < 1 || a.SendsPerHour < 1 ||
		a.AttemptsPerEmail10Min < 1 || a.AttemptsPerIP10Min < 1 ||
		a.MinPasswordLength < 8 || a.MaxPasswordLength < a.MinPasswordLength || a.MaxPasswordLength > 256 ||
		a.HashConcurrency < 1 || a.HashConcurrency > 32 {
		return fmt.Errorf("invalid Auth limits or durations")
	}
	m := c.Mail
	if m.Mode == "disabled" {
		return nil
	}
	if m.Mode != "smtp" {
		return fmt.Errorf("EMAIL_MODE must be disabled or smtp")
	}
	host, port, err := net.SplitHostPort(m.Addr)
	if err != nil || host == "" || port == "" || m.Timeout <= 0 || m.Timeout > 5*time.Second {
		return fmt.Errorf("invalid SMTP address or timeout")
	}
	from, err := mail.ParseAddress(m.From)
	if err != nil || from.Address != m.From || from.Name != "" || strings.ContainsAny(m.From, "\r\n") {
		return fmt.Errorf("EMAIL_FROM must be a single mailbox")
	}
	if strings.TrimSpace(m.Password) == "" {
		return fmt.Errorf("EMAIL_PASSWORD is required in smtp mode")
	}
	return nil
}
