package middleware

import (
	"net/http"
	"testing"
)

func TestCloneRequestHeadersRedactsAuthorization(t *testing.T) {
	headers := http.Header{
		"authorization": []string{"Bearer sensitive-token"},
		"Content-Type":  []string{"application/json"},
	}

	cloned := cloneRequestHeaders(headers)

	if got := cloned["authorization"]; len(got) != 1 || got[0] != "[REDACTED]" {
		t.Fatalf("authorization header = %v, want [REDACTED]", got)
	}
	if got := cloned["Content-Type"]; len(got) != 1 || got[0] != "application/json" {
		t.Fatalf("content type header = %v, want application/json", got)
	}
	if got := headers["authorization"]; len(got) != 1 || got[0] != "Bearer sensitive-token" {
		t.Fatalf("original authorization header changed to %v", got)
	}
}
