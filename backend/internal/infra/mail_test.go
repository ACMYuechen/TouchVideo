package infra

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
)

// Exercise the real SMTP client over loopback with a private test certificate.
// No external mailbox or network access is involved.
func TestSMTP(t *testing.T) {
	cert := httptest.NewTLSServer(nil)
	defer cert.Close()
	roots := x509.NewCertPool()
	roots.AddCert(cert.Certificate())
	for _, reject := range []bool{false, true} {
		listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: cert.TLS.Certificates, MinVersion: tls.VersionTLS12})
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		done := make(chan error, 1)
		go func() { done <- acceptMail(listener, reject) }()
		mailer := SMTP{Config: config.MailConfig{
			Mode: "smtp", Addr: listener.Addr().String(), From: "sender@example.org", Password: "fixture-secret", Timeout: 3 * time.Second,
		}, roots: roots}
		err = mailer.SendCode(context.Background(), "to@example.org", account.PurposeLogin, "012345", 5*time.Minute)
		if (!reject && err != nil) || (reject && err != account.ErrMail) {
			t.Fatalf("unexpected SMTP result: %v", err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(4 * time.Second):
			t.Fatal("SMTP server did not finish")
		}
	}
}

func acceptMail(listener net.Listener, reject bool) error {
	conn, err := listener.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(4 * time.Second))
	server := textproto.NewConn(conn)
	server.PrintfLine("220 test ESMTP")
	for _, step := range []struct{ command, reply string }{
		{"EHLO ", "250-test\r\n250 AUTH PLAIN"},
		{"AUTH PLAIN ", "235 authenticated"},
		{"MAIL FROM:<sender@example.org>", "250 ok"},
		{"RCPT TO:<to@example.org>", "250 ok"},
		{"DATA", "354 go ahead"},
	} {
		line, err := server.ReadLine()
		if err != nil || !strings.HasPrefix(line, step.command) {
			return fmt.Errorf("SMTP expected %s", step.command)
		}
		server.PrintfLine("%s", step.reply)
	}
	data, err := server.ReadDotBytes()
	if err != nil || !strings.Contains(string(data), "登录验证码为 012345") || strings.Contains(string(data), "fixture-secret") {
		return fmt.Errorf("invalid email content")
	}
	if reject {
		return server.PrintfLine("550 rejected")
	}
	server.PrintfLine("250 queued")
	if line, err := server.ReadLine(); err != nil || line != "QUIT" {
		return fmt.Errorf("missing QUIT")
	}
	return server.PrintfLine("221 bye")
}
