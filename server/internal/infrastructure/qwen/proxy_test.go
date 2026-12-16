package qwen

import (
	"net/http"
	"testing"
)

func TestQwenProxy(t *testing.T) {
	req, _ := http.NewRequest("GET", "https://example.com", nil)
	t.Setenv("QWEN_PROXY", "http://127.0.0.1:10809")
	proxy, err := transport.Proxy(req)
	if err != nil || proxy == nil || proxy.Host != "127.0.0.1:10809" {
		t.Fatal("Qwen proxy not selected")
	}
	t.Setenv("QWEN_PROXY", "invalid")
	if _, err := transport.Proxy(req); err == nil {
		t.Fatal("expected proxy configuration error")
	}
}
