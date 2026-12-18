package middleware

import (
	"context"
	"crypto/rand"
	"net/http"
	"regexp"

	"github.com/zeromicro/go-zero/core/logx"
)

type requestIDKey struct{}

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func RequestID(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if !validRequestID.MatchString(id) {
			id = rand.Text()
		}
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		ctx = logx.ContextWithFields(ctx, logx.Field("request_id", id))
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("Cache-Control", "no-store")
		logx.WithContext(ctx).Infof("request %s %s", r.Method, r.URL.Path)
		next(w, r.WithContext(ctx))
	}
}

func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
