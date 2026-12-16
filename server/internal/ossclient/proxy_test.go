package ossclient

import "testing"

func TestSharedProxy(t *testing.T) {
	for _, proxy := range []string{"", "http://127.0.0.1:10809"} {
		t.Setenv("HTTPS_PROXY", proxy)
		client, err := New("https://oss-cn-beijing.aliyuncs.com", "test", "test")
		if err != nil {
			t.Fatal(err)
		}
		if client.Config.IsUseProxy != (proxy != "") || client.Config.ProxyHost != proxy {
			t.Fatal("OSS did not follow HTTPS_PROXY")
		}
	}
}
