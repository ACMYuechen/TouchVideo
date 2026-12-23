package account

import (
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"net"
	"net/http"
)

func parseRequest(r *http.Request, dst any) error {
	return middleware.ParseJSON(r, dst)
}

// The local API is directly exposed. Don't trust client-supplied proxy headers.
func peerIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "unknown"
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return "unknown"
	}
	return ip.String()
}
