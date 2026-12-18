// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type userKey struct{}

func CurrentUser(ctx context.Context) (account.Users, error) {
	user, ok := ctx.Value(userKey{}).(account.Users)
	if !ok {
		return account.Users{}, account.ErrSession
	}
	return user, nil
}

func Bearer(r *http.Request) string {
	if len(r.Header.Values("Authorization")) != 1 {
		return ""
	}
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return token
}

type SessionMiddleware struct {
	authenticate func(context.Context, string) (account.Users, error)
}

func NewSessionMiddleware(authenticate func(context.Context, string) (account.Users, error)) *SessionMiddleware {
	return &SessionMiddleware{authenticate: authenticate}
}

func (m *SessionMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := m.authenticate(r.Context(), Bearer(r))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		ctx := context.WithValue(r.Context(), userKey{}, user)
		next(w, r.WithContext(ctx))
	}
}
