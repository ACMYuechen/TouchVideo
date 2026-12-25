//go:build integration

package account_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	handler "github.com/ACMYuechen/TouchVideo/backend/internal/handler/account"
	logic "github.com/ACMYuechen/TouchVideo/backend/internal/logic/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type mailbox struct {
	address, purpose, code string
	fail                   bool
}

func (m *mailbox) SendCode(_ context.Context, address, purpose, code string, _ time.Duration) error {
	m.address, m.purpose, m.code = address, purpose, code
	if m.fail {
		return errors.New("private provider failure")
	}
	return nil
}

type fixture struct {
	*testing.T
	*svc.ServiceContext
	mail *mailbox
}

func setup(t *testing.T, configure func(*config.AuthConfig)) *fixture {
	t.Helper()
	if os.Getenv("TOUCHVIDEO_TEST_ENV") != "1" || os.Getenv("TOUCHVIDEO_API_URL") == "" {
		t.Fatal("run via make test")
	}
	c, err := config.Load(os.Getenv("TOUCHVIDEO_CONFIG"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Mail.Mode != "disabled" {
		t.Fatal("test API must have outbound mail disabled")
	}
	c.Auth.SendCooldown = time.Second
	if configure != nil {
		configure(&c.Auth)
	}
	mail := new(mailbox)
	service, err := svc.NewWithSender(c, mail)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { service.Close() })
	httpx.SetErrorHandlerCtx(response.ErrorHandler)
	return &fixture{t, service, mail}
}

type body = map[string]string

// Only delivery uses an in-process handler. The actual Compose API consumes
// the same Redis challenges, persists users and serves every other request.
func (f *fixture) request(method, path, token string, payload body, status int, code string) json.RawMessage {
	f.Helper()
	var raw []byte
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			f.Fatal(err)
		}
		raw = data
	}
	req, err := http.NewRequest(method, os.Getenv("TOUCHVIDEO_API_URL")+"/api/v1/"+path, bytes.NewReader(raw))
	if err != nil {
		f.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "auth-integration")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	var resp *http.Response
	if path == "auth/email-codes" {
		req.RemoteAddr = "192.0.2.1:4567"
		recorder := httptest.NewRecorder()
		middleware.RequestID(handler.SendEmailCodeHandler(f.ServiceContext))(recorder, req)
		resp = recorder.Result()
	} else {
		resp, err = (&http.Client{Timeout: 12 * time.Second}).Do(req)
		if err != nil {
			f.Fatal(err)
		}
	}
	defer resp.Body.Close()
	var result struct {
		Code      string
		RequestID string `json:"request_id"`
		Data      json.RawMessage
	}
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		f.Fatalf("%s: invalid response, HTTP %d", path, resp.StatusCode)
	}
	if resp.StatusCode != status || result.Code != code || result.RequestID != "auth-integration" || resp.Header.Get("Cache-Control") != "no-store" {
		f.Fatalf("%s: got HTTP %d %s, wanted %d %s with request ID and no-store", path, resp.StatusCode, result.Code, status, code)
	}
	if status != 200 || (path != "auth/login/code" && path != "auth/login/password" && path != "users/me" && path != "schools" && path != "users/me/school" && !strings.HasPrefix(path, "admin/videos?")) {
		if string(result.Data) != "null" {
			f.Fatalf("%s unexpectedly returned data", path)
		}
	}
	return result.Data
}

func (f *fixture) send(email, purpose, token string) string {
	f.Helper()
	f.mail.code = ""
	payload := body{"purpose": purpose}
	if purpose != "set_password" {
		payload["email"] = email
	}
	f.request("POST", "auth/email-codes", token, payload, 200, "OK")
	if f.mail.address != email || f.mail.purpose != purpose || len(f.mail.code) != 6 {
		f.Fatal("message did not reach expected mailbox")
	}
	return f.mail.code
}

func (f *fixture) login(kind, email, credential string) types.LoginData {
	f.Helper()
	var data types.LoginData
	raw := f.request("POST", "auth/login/"+kind, "", body{"email": email, kind: credential}, 200, "OK")
	if json.Unmarshal(raw, &data) != nil || data.Token == "" || data.ExpiresAt <= time.Now().Unix() || data.User.ID == "" || bytes.Contains(raw, []byte("password_hash")) {
		f.Fatal("invalid login response")
	}
	return data
}

func (f *fixture) count(email string, want int64) {
	f.Helper()
	var n int64
	if err := f.DB.Model(&accountmodel.Users{}).Where("email = ?", email).Count(&n).Error; err != nil || n != want {
		f.Fatalf("expected %d users, got %d", want, n)
	}
}

func TestLoginLifecycle(t *testing.T) {
	f := setup(t, nil)
	const email = "Member+test@example.org"
	const pass = "a valid password for testing"
	const next = "new passphrase for the next login"
	f.request("GET", "users/me", "", nil, 401, "UNAUTHENTICATED")
	f.request("POST", "auth/email-codes", "", body{"purpose": "set_password"}, 401, "UNAUTHENTICATED")
	f.request("POST", "auth/login/password", "", body{"email": email, "password": pass}, 401, "AUTH_FAILED")
	otp := f.send(email, "login", "")
	f.count(email, 0)
	f.request("POST", "auth/email-codes", "", body{"purpose": "login", "email": email}, 429, "RATE_LIMITED")
	f.request("POST", "auth/password/reset", "", body{"email": email, "code": otp, "new_password": pass}, 400, "CODE_INVALID")
	login := f.login("code", " Member+test@EXAMPLE.ORG ", otp)
	if login.User.Email != email || login.User.HasPassword {
		t.Fatal("incorrect initial account")
	}
	f.count(email, 1)
	f.count("member+test@example.org", 0)
	f.request("POST", "auth/login/code", "", body{"email": email, "code": otp}, 400, "CODE_INVALID")
	f.request("POST", "auth/login/password", "", body{"email": email, "password": pass}, 401, "AUTH_FAILED")
	f.request("POST", "auth/email-codes", login.Token, body{"purpose": "set_password", "email": "other@example.org"}, 400, "INVALID_ARGUMENT")
	time.Sleep(1100 * time.Millisecond)
	otp = f.send(email, "set_password", login.Token)
	f.request("POST", "auth/login/code", "", body{"email": email, "code": otp}, 400, "CODE_INVALID")
	f.request("PUT", "users/me/password", login.Token, body{"code": otp, "new_password": "short"}, 400, "PASSWORD_POLICY")
	f.request("PUT", "users/me/password", login.Token, body{"code": otp, "new_password": pass}, 200, "OK")
	f.request("GET", "users/me", login.Token, nil, 401, "UNAUTHENTICATED")
	f.request("POST", "auth/login/password", "", body{"email": email, "password": "wrong"}, 401, "AUTH_FAILED")
	a := f.login("password", email, pass)
	if a.User.ID != login.User.ID || !a.User.HasPassword {
		t.Fatal("login channels do not share credentials")
	}
	var me types.CurrentUser
	if json.Unmarshal(f.request("GET", "users/me", a.Token, nil, 200, "OK"), &me) != nil || me != a.User {
		t.Fatal("incorrect current account")
	}
	b := f.login("password", email, pass)
	time.Sleep(1100 * time.Millisecond)
	otp = f.send(email, "reset_password", "")
	f.request("PUT", "users/me/password", a.Token, body{"code": otp, "new_password": next}, 400, "CODE_INVALID")
	f.request("POST", "auth/password/reset", "", body{"email": email, "code": otp, "new_password": next}, 200, "OK")
	for _, old := range []string{a.Token, b.Token} {
		f.request("GET", "users/me", old, nil, 401, "UNAUTHENTICATED")
	}
	f.request("POST", "auth/login/password", "", body{"email": email, "password": pass}, 401, "AUTH_FAILED")
	c := f.login("password", email, next)
	for range 2 {
		f.request("POST", "auth/logout", c.Token, nil, 200, "OK")
	}
	f.request("GET", "users/me", c.Token, nil, 401, "UNAUTHENTICATED")
	f.count(email, 1)
}

func TestStalePasswordChange(t *testing.T) {
	f := setup(t, nil)
	const email = "stale@example.org"
	first := f.login("code", email, f.send(email, "login", ""))
	time.Sleep(1100 * time.Millisecond)
	code := f.send(email, "set_password", first.Token)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/api/v1/users/me/password", nil)
	req.Header.Set("Authorization", "Bearer "+first.Token)
	var updateErr error
	f.Session(func(_ http.ResponseWriter, r *http.Request) {
		// Simulate a concurrent password change after the middleware took its snapshot.
		user, err := middleware.CurrentUser(r.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := f.DB.Model(&accountmodel.Users{}).Where("id = ?", user.ID).Update("auth_version", user.AuthVersion+1).Error; err != nil {
			t.Fatal(err)
		}
		l := logic.NewSetPasswordLogic(r.Context(), f.Account)
		_, updateErr = l.SetPassword(&types.SetPasswordRequest{Code: code, NewPassword: "stale credential attempt"}, "192.0.2.16")
	})(httptest.NewRecorder(), req)
	if updateErr != accountmodel.ErrChanged {
		t.Fatal("an outdated account version must not change the password")
	}
}

func TestConcurrentFirstLogin(t *testing.T) {
	f := setup(t, nil)
	const email = "race@example.org"
	otp := f.send(email, "login", "")
	results := make(chan error, 8)
	for range cap(results) {
		go func() {
			l := logic.NewLoginByCodeLogic(t.Context(), f.Account)
			_, err := l.LoginByCode(&types.CodeLoginRequest{Email: email, Code: otp}, "192.0.2.11")
			results <- err
		}()
	}
	wins := 0
	for range cap(results) {
		switch err := <-results; err {
		case nil:
			wins++
		case accountmodel.ErrCode:
		default:
			t.Fatal(err)
		}
	}
	if wins != 1 {
		t.Fatalf("one code issued %d sessions", wins)
	}
	f.count(email, 1)
	// A second valid challenge must resolve to the same existing row.
	time.Sleep(1100 * time.Millisecond)
	f.login("code", email, f.send(email, "login", ""))
	f.count(email, 1)
}

func TestExpiryFailureAndLimits(t *testing.T) {
	f := setup(t, func(a *config.AuthConfig) { a.CodeTTL = time.Second; a.SessionTTL = time.Second })
	ctx := context.Background()
	const expired = "expired@example.org"
	const live = "session@example.org"
	otp := f.send(expired, "login", "")
	byCode := logic.NewLoginByCodeLogic(ctx, f.Account)
	session, err := byCode.LoginByCode(&types.CodeLoginRequest{Email: live, Code: f.send(live, "login", "")}, "192.0.2.12")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond)
	f.request("POST", "auth/login/code", "", body{"email": expired, "code": otp}, 400, "CODE_INVALID")
	f.request("GET", "users/me", session.Data.Token, nil, 401, "UNAUTHENTICATED")
	const failed = "failed@example.org"
	f.mail.fail = true
	f.request("POST", "auth/email-codes", "", body{"email": failed, "purpose": "login"}, 503, "EMAIL_SEND_FAILED")
	f.request("POST", "auth/login/code", "", body{"email": failed, "code": f.mail.code}, 400, "CODE_INVALID")
	f.mail.fail = false
	const unknown = "unregistered@example.org"
	reset := f.send(unknown, "reset_password", "")
	f.request("POST", "auth/password/reset", "", body{"email": unknown, "code": reset, "new_password": "valid but no account exists"}, 400, "CODE_INVALID")
	f.count(unknown, 0)

	const limited = "limit@example.org"
	code := f.send(limited, "login", "")
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for range f.Config.Auth.CodeAttempts {
		if _, err := byCode.LoginByCode(&types.CodeLoginRequest{Email: limited, Code: wrong}, "192.0.2.13"); err != accountmodel.ErrCode {
			t.Fatal("wrong OTP accepted")
		}
	}
	if _, err := byCode.LoginByCode(&types.CodeLoginRequest{Email: limited, Code: code}, "192.0.2.13"); err != accountmodel.ErrCode {
		t.Fatal("exhausted challenge accepted")
	}
	byPassword := logic.NewLoginByPasswordLogic(ctx, f.Account)
	bad := &types.PasswordLoginRequest{Email: limited, Password: "bad"}
	for range f.Config.Auth.AttemptsPerEmail10Min {
		if _, err := byPassword.LoginByPassword(bad, "192.0.2.13"); err != accountmodel.ErrAuth {
			t.Fatal("unexpected password failure")
		}
	}
	if _, err := byPassword.LoginByPassword(bad, "192.0.2.14"); err != accountmodel.ErrRate {
		t.Fatal("password quota bypassed by changing IP")
	}
}

func TestIPQuotasAndDependencyFailures(t *testing.T) {
	f := setup(t, func(a *config.AuthConfig) { a.SendsPerIP10Min = 1; a.AttemptsPerIP10Min = 1 })
	ctx := context.Background()
	const email = "dependencies@example.org"
	const ip = "192.0.2.21"
	send := logic.NewSendEmailCodeLogic(ctx, f.Account)
	if _, err := send.SendEmailCode(&types.EmailCodeRequest{Email: email, Purpose: "login"}, "", ip); err != nil {
		t.Fatal(err)
	}
	if _, err := send.SendEmailCode(&types.EmailCodeRequest{Email: "another@example.org", Purpose: "login"}, "", ip); err != accountmodel.ErrRate {
		t.Fatal("IP send limit bypassed")
	}
	byCode := logic.NewLoginByCodeLogic(ctx, f.Account)
	login, err := byCode.LoginByCode(&types.CodeLoginRequest{Email: email, Code: f.mail.code}, ip)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = byCode.LoginByCode(&types.CodeLoginRequest{Email: "another@example.org", Code: "111111"}, ip); err != accountmodel.ErrRate {
		t.Fatal("IP verification limit bypassed")
	}
	token := login.Data.Token
	if _, err = f.Account.Authenticate(ctx, token); err != nil {
		t.Fatal(err)
	}
	if err := f.DB.Model(&accountmodel.Users{}).Where("email = ?", email).Update("status", "disabled").Error; err != nil {
		t.Fatal(err)
	}
	f.request("GET", "users/me", token, nil, 401, "UNAUTHENTICATED")
	pool, _ := f.DB.DB()
	if err = pool.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = f.Account.Authenticate(ctx, token); err != accountmodel.ErrDependency {
		t.Fatal("MySQL outage did not fail closed")
	}
	if err = f.Redis.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = f.Account.Authenticate(ctx, token); err != accountmodel.ErrDependency {
		t.Fatal("Redis outage did not fail closed")
	}
	if _, err = logic.NewLogoutLogic(ctx, f.Account).Logout(token); err != accountmodel.ErrDependency {
		t.Fatal("logout falsely reported success")
	}
}
