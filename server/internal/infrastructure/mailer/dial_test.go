package mailer

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSMTPProxyDenied(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "CONNECT" || r.Host != "smtp.example.org:465" {
			t.Errorf("unexpected request %s %s", r.Method, r.Host)
		}
		w.WriteHeader(http.StatusForbidden)
	}))
	defer proxy.Close()
	if _, err := dialSMTP("smtp.example.org", proxy.URL); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("expected proxy refusal, got %v", err)
	}
}
