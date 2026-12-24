package mailer

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"
)

func dialSMTP(host, proxy string) (*tls.Conn, error) {
	target := net.JoinHostPort(host, "465")
	cfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	dialer := net.Dialer{Deadline: time.Now().Add(15 * time.Second)}
	if proxy == "" {
		return tls.DialWithDialer(&dialer, "tcp", target, cfg)
	}
	u, err := url.Parse(proxy)
	if err != nil || u.Scheme != "http" || u.Hostname() == "" || u.User != nil {
		return nil, fmt.Errorf("SMTP requires an HTTP proxy without credentials")
	}
	addr := u.Host
	if u.Port() == "" {
		addr = net.JoinHostPort(u.Hostname(), "80")
	}
	raw, err := dialer.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	ready := false
	defer func() {
		if !ready {
			raw.Close()
		}
	}()
	if err := raw.SetDeadline(dialer.Deadline); err != nil {
		return nil, err
	}
	req := &http.Request{Method: http.MethodConnect, URL: &url.URL{Host: target}, Host: target}
	if err := req.Write(raw); err != nil {
		return nil, err
	}
	resp, err := http.ReadResponse(bufio.NewReader(raw), req)
	if err != nil {
		return nil, fmt.Errorf("SMTP proxy response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SMTP proxy CONNECT returned %d", resp.StatusCode)
	}
	conn := tls.Client(raw, cfg)
	if err := conn.Handshake(); err != nil {
		return nil, err
	}
	ready = true
	return conn, nil
}
