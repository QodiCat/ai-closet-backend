package ossclient

import (
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"os"
)

// New applies the optional OSS-only proxy to the SDK's custom transport.
func New(endpoint, id, secret string, opts ...oss.ClientOption) (*oss.Client, error) {
	if proxy := os.Getenv("ALIYUN_OSS_PROXY"); proxy != "" {
		opts = append(opts, oss.Proxy(proxy))
	}
	return oss.New(endpoint, id, secret, opts...)
}
