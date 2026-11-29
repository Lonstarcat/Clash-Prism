//go:build !windows

package mihomo

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

func buildDialContext(endpoint string) (baseHTTP string, baseWS string, dial func(ctx context.Context, network, addr string) (net.Conn, error)) {
	ep := strings.TrimSpace(endpoint)
	if strings.HasPrefix(ep, "unix://") {
		sockPath := strings.TrimPrefix(ep, "unix://")
		return "http://localhost", "ws://localhost", func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			d.Timeout = 5 * time.Second
			return d.DialContext(ctx, "unix", sockPath)
		}
	}
	if strings.HasPrefix(ep, "pipe://") {
		return "http://localhost", "ws://localhost", func(ctx context.Context, _, _ string) (net.Conn, error) {
			return nil, fmt.Errorf("windows named pipes are not supported on this OS")
		}
	}
	norm := normalizeControllerEndpoint(ep)
	if norm == "" {
		norm = "http://127.0.0.1:9097"
	}
	ws := strings.Replace(norm, "https://", "wss://", 1)
	ws = strings.Replace(ws, "http://", "ws://", 1)
	d := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
	return norm, ws, d.DialContext
}
