package infra

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
)

// SMTP uses implicit TLS (QQ port 465). Keep provider errors out of logs and
// never fall back to plaintext or a development code when mail is disabled.
type SMTP struct {
	Config config.MailConfig
	roots  *x509.CertPool
}

func (s SMTP) SendCode(ctx context.Context, email, purpose, code string, ttl time.Duration) error {
	if s.Config.Mode != "smtp" {
		return account.ErrMail
	}
	action := map[string]string{
		account.PurposeLogin:         "登录",
		account.PurposeResetPassword: "重置密码",
		account.PurposeSetPassword:   "设置密码",
	}[purpose]
	if action == "" {
		return account.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, s.Config.Timeout)
	defer cancel()
	host, _, err := net.SplitHostPort(s.Config.Addr)
	if err != nil {
		return account.ErrMail
	}
	dialer := tls.Dialer{NetDialer: &net.Dialer{Timeout: 2 * time.Second}, Config: &tls.Config{
		ServerName: host, RootCAs: s.roots, MinVersion: tls.VersionTLS12,
	}}
	conn, err := dialer.DialContext(ctx, "tcp", s.Config.Addr)
	if err != nil {
		return account.ErrMail
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if conn.SetDeadline(deadline) != nil {
		return account.ErrMail
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return account.ErrMail
	}
	defer client.Close()
	credentials := smtp.PlainAuth("", s.Config.From, s.Config.Password, host)
	if client.Auth(credentials) != nil || client.Mail(s.Config.From) != nil || client.Rcpt(email) != nil {
		return account.ErrMail
	}
	body, err := client.Data()
	if err != nil {
		return account.ErrMail
	}
	subject := mime.BEncoding.Encode("UTF-8", "TouchVideo "+action+"验证码")
	_, err = fmt.Fprintf(body, "From: TouchVideo <%s>\r\nTo: <%s>\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n你的%s验证码为 %s，%d 秒内有效。请勿转发。如非本人操作，请忽略本邮件。\r\n",
		s.Config.From, email, subject, time.Now().Format(time.RFC1123Z), action, code, int(ttl.Seconds()))
	if err != nil || body.Close() != nil {
		return account.ErrMail
	}
	// The DATA reply is authoritative even if QUIT times out.
	_ = client.Quit()
	return nil
}
