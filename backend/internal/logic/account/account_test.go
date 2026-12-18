package account

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ACMYuechen/TouchVideo/backend/internal/config"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
)

func TestCommonLogicKeepsRequestsSeparate(t *testing.T) {
	common := &CommonLogic{}
	session := middleware.NewSessionMiddleware(func(_ context.Context, token string) (accountmodel.Users, error) {
		return accountmodel.Users{ID: 1, Email: token + "@example.org"}, nil
	})
	var requests []*MeLogic
	handle := middleware.RequestID(session.Handle(func(_ http.ResponseWriter, r *http.Request) {
		requests = append(requests, NewMeLogic(r.Context(), common))
	}))
	for _, id := range []string{"first", "second"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		req.Header.Set("Authorization", "Bearer "+id)
		req.Header.Set("X-Request-ID", id)
		handle(httptest.NewRecorder(), req)
	}
	// Resolve both only after constructing the second request.
	if len(requests) != 2 {
		t.Fatal("expected two authenticated requests")
	}
	for i, id := range []string{"first", "second"} {
		resp, err := requests[i].Me()
		if err != nil || resp.RequestID != id || resp.Data.Email != id+"@example.org" {
			t.Fatalf("request state mixed for %s", id)
		}
	}
	if _, err := NewMeLogic(t.Context(), common).Me(); err != accountmodel.ErrSession {
		t.Fatal("request without credentials inherited a session")
	}
}

func TestNormalizeEmail(t *testing.T) {
	got, err := normalizeEmail("  School.Tag+App@EXAMPLE.EDU ")
	if err != nil || got != "School.Tag+App@example.edu" {
		t.Fatal("local part changed or domain not normalized")
	}
	for _, raw := range []string{"", "name@example", "a..b@x.io", "A <a@x.io>", "a@-bad.io", "a@x.io,b@x.io", "a@x.io\r\nBcc: b@x.io", "a@x.io\n", "张三@example.edu", "a@b..io", strings.Repeat("x", 65) + "@x.io"} {
		if _, err := normalizeEmail(raw); err != accountmodel.ErrInvalid {
			t.Errorf("accepted invalid mailbox %q", raw)
		}
	}
}

func TestPasswordStorage(t *testing.T) {
	l := &CommonLogic{policy: config.AuthConfig{MinPasswordLength: 15, MaxPasswordLength: 128}, hashSlots: make(chan struct{}, 1)}
	ctx := context.Background()
	for _, bad := range []string{"short", strings.Repeat("a", 15), "passwordpassword", strings.Repeat("密码", 65)} {
		if l.checkPassword(bad) != accountmodel.ErrPasswordPolicy {
			t.Error("invalid password accepted")
		}
	}
	pass := " 我的新密码有空格和 Unicode  "
	if err := l.checkPassword(pass); err != nil {
		t.Fatal(err)
	}
	a, err := l.hashPassword(ctx, pass)
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.hashPassword(ctx, pass)
	if err != nil || a == b || !strings.HasPrefix(a, "$argon2id$") || strings.Contains(a, pass) {
		t.Fatal("password hash missing salt or unsafe")
	}
	malformed := "$argon2id$v=19$m=999999999,t=1000,p=1000$x$y"
	for _, tc := range []struct {
		hash     *string
		password string
		want     bool
	}{
		{&a, pass, true}, {&b, strings.TrimSpace(pass), false}, {nil, pass, false}, {&malformed, pass, false},
	} {
		ok, err := l.verifyPassword(ctx, tc.hash, tc.password)
		if err != nil || ok != tc.want {
			t.Error("unexpected password verification result")
		}
	}
}
