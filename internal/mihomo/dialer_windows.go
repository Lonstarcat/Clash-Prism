//go:build windows

package mihomo

import (
	"context"
	"net"
	"os"
	"strings"
	"time"
)

type pipeConn struct {
	*os.File
	path string
}

type pipeAddr string

func (p pipeAddr) Network() string { return "pipe" }
func (p pipeAddr) String() string  { return string(p) }

func (c *pipeConn) LocalAddr() net.Addr  { return pipeAddr(c.path) }
func (c *pipeConn) RemoteAddr() net.Addr { return pipeAddr(c.path) }

func buildDialContext(endpoint string) (baseHTTP string, baseWS string, dial func(ctx context.Context, network, addr string) (net.Conn, error)) {
	ep := strings.TrimSpace(endpoint)
	if strings.HasPrefix(ep, "pipe://") {
		pipePath := strings.TrimPrefix(ep, "pipe://")
		return "http://localhost", "ws://localhost", func(ctx context.Context, _, _ string) (net.Conn, error) {
			f, err := os.OpenFile(pipePath, os.O_RDWR, 0)
			if err != nil {
				return nil, err
			}
			return &pipeConn{File: f, path: pipePath}, nil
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
