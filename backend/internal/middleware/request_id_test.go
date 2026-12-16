package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestIDValidatesUntrustedHeader(t *testing.T) {
	for _, input := range []string{"", "test-request_123", "bad\r\nheader", strings.Repeat("x", 65)} {
		t.Run(input, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
			r.Header.Set("X-Request-ID", input)
			w := httptest.NewRecorder()
			var fromContext string
			RequestID(func(w http.ResponseWriter, r *http.Request) {
				fromContext = RequestIDFrom(r.Context())
				w.WriteHeader(http.StatusOK)
			})(w, r)
			id := w.Header().Get("X-Request-ID")
			if !validRequestID.MatchString(id) || fromContext != id {
				t.Fatal("response and context must carry the same valid request ID")
			}
			if input == "test-request_123" && id != input {
				t.Fatal("valid incoming request ID was not preserved")
			}
		})
	}
}
