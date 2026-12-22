package config

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func TestAccountConfiguration(t *testing.T) {
	t.Setenv("MYSQL_PASSWORD", "db-fixture")
	t.Setenv("REDIS_PASSWORD", "cache-fixture")
	t.Setenv("EMAIL_MODE", "disabled")
	t.Setenv("AUTH_SECRET", "")
	c, err := Load("../../etc/touchvideo-api.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if c.Middlewares.Log {
		t.Fatal("unsafe HTTP logger enabled")
	}
	if c.ValidateAccount() == nil {
		t.Fatal("missing authentication key accepted")
	}
	secret := make([]byte, 32)
	rand.Read(secret)
	c.Auth.Secret = base64.StdEncoding.EncodeToString(secret)
	if err := c.ValidateAccount(); err != nil {
		t.Fatal(err)
	}
	schools := c.Schools
	for _, invalid := range [][]SchoolConfig{
		{{ID: "a", Name: "One"}, {ID: "a", Name: "Two"}},
		{{ID: "bad id", Name: "One"}},
		{{ID: "a", Name: "  "}},
		{{ID: strings.Repeat("a", 33), Name: "One"}},
	} {
		c.Schools = invalid
		if c.ValidateAccount() == nil {
			t.Fatal("accepted invalid school configuration")
		}
	}
	c.Schools = schools
	c.Mail.Mode = "smtp"
	c.Mail.Password = "private-fixture"
	c.Mail.From = "bad\r\nBcc: another@example.org"
	if err := c.ValidateAccount(); err == nil || strings.Contains(err.Error(), c.Mail.Password) {
		t.Fatal("invalid SMTP configuration accepted or disclosed")
	}
	c.Mail.From = "sender@example.org"
	if err := c.ValidateAccount(); err != nil {
		t.Fatal(err)
	}
	c.Mail.Password = ""
	if c.ValidateAccount() == nil {
		t.Fatal("missing mail secret accepted")
	}
}
