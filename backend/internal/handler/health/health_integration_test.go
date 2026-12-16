//go:build integration

package health

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestHTTPContract(t *testing.T) {
	base := os.Getenv("TOUCHVIDEO_API_URL")
	if os.Getenv("TOUCHVIDEO_TEST_ENV") != "1" || base == "" {
		t.Fatal("run HTTP integration tests through make test")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	for _, tc := range []struct {
		path   string
		status int
		code   string
	}{
		{"/healthz", http.StatusOK, "OK"},
		{"/readyz", http.StatusOK, "OK"},
		{"/missing", http.StatusNotFound, "NOT_FOUND"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			r, err := http.NewRequest(http.MethodGet, base+tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			r.Header.Set("X-Request-ID", "integration-request")
			resp, err := client.Do(r)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var body struct {
				Code      string `json:"code"`
				RequestID string `json:"request_id"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tc.status || body.Code != tc.code {
				t.Fatalf("unexpected response: %d %+v", resp.StatusCode, body)
			}
			if body.RequestID != "integration-request" || resp.Header.Get("X-Request-ID") != body.RequestID {
				t.Fatal("request ID was not propagated through HTTP")
			}
		})
	}
}
