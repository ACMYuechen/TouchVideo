package account

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net"
	"net/http"
	"unicode/utf8"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
)

// Accept credentials only from a bounded JSON body. Never reflect parser
// errors (which may contain the submitted values) into the public response.
func parseRequest(r *http.Request, dst any) error {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return accountmodel.ErrInvalid
	}
	const maxBytes = 8192
	data, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
	if err != nil || len(data) > maxBytes || !utf8.Valid(data) {
		return accountmodel.ErrInvalid
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(dst) != nil || decoder.Decode(new(any)) != io.EOF {
		return accountmodel.ErrInvalid
	}
	return nil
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
