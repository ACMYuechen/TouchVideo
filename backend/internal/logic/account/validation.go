package account

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
)

func normalizeEmail(raw string) (string, error) {
	if strings.ContainsAny(raw, "\r\n") {
		return "", accountmodel.ErrInvalid
	}
	email := strings.TrimSpace(raw)
	local, domain, ok := strings.Cut(email, "@")
	if !ok || len(email) > 254 || len(local) > 64 || strings.ContainsAny(local, "\"\\") || !strings.Contains(domain, ".") {
		return "", accountmodel.ErrInvalid
	}
	for _, c := range email {
		if c <= 32 || c >= 127 {
			return "", accountmodel.ErrInvalid
		}
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Name != "" || parsed.Address != email {
		return "", accountmodel.ErrInvalid
	}
	domain = strings.ToLower(domain)
	for _, label := range strings.Split(domain, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", accountmodel.ErrInvalid
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return "", accountmodel.ErrInvalid
			}
		}
	}
	return local + "@" + domain, nil
}

func (l *CommonLogic) checkPassword(password string) error {
	n := utf8.RuneCountInString(password)
	if !utf8.ValidString(password) || n < l.policy.MinPasswordLength || n > l.policy.MaxPasswordLength {
		return accountmodel.ErrPasswordPolicy
	}
	first, _ := utf8.DecodeRuneInString(password)
	if strings.Trim(password, string(first)) == "" {
		return accountmodel.ErrPasswordPolicy
	}
	switch strings.ToLower(strings.TrimSpace(password)) {
	case "", "123456789012345", "1234567890123456", "passwordpassword", "password123456789", "qwertyuiopasdfgh", "iloveyouiloveyou":
		return accountmodel.ErrPasswordPolicy
	}
	return nil
}

func validCode(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
