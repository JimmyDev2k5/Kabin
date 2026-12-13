package browseruse

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerifyServerSecurityAndSSRF(t *testing.T) {
	d := &Desktop{}
	srv, err := StartVerifyServer(d)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	// Rejects missing or wrong bearer token.
	req := httptest.NewRequest(http.MethodPost, "/open", strings.NewReader(`{"url":"http://localhost:3000"}`))
	w := httptest.NewRecorder()
	srv.auth(srv.handleOpen)(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w.Code)
	}

	// Rejects SSRF hosts like localhost.evil.com and self-port.
	for _, bad := range []string{
		"http://localhost.evil.com/",
		"https://example.com/",
		"file:///etc/passwd",
		fmt.Sprintf("http://127.0.0.1:%d/", srv.port),
	} {
		if _, err := srv.validateLocalURL(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}

	// Accepts valid localhost and 127.0.0.1 URLs.
	for _, good := range []string{"http://localhost:5173/app", "http://127.0.0.1:8080/"} {
		if _, err := srv.validateLocalURL(good); err != nil {
			t.Fatalf("expected %q to be accepted, got %v", good, err)
		}
	}
}
