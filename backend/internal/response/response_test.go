package response

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestUnexpectedErrorDoesNotExposeDetails(t *testing.T) {
	status, body := ErrorHandler(context.Background(), errors.New("database password=private-secret"))
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusInternalServerError || strings.Contains(string(data), "private-secret") {
		t.Fatalf("unexpected error was not safely mapped: %d %s", status, data)
	}
}
