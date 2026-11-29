package collector

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/clash-prism/clash-prism/internal/config"
	"github.com/clash-prism/clash-prism/internal/store"
	"github.com/gorilla/websocket"
)

func TestCollectorLiveAndDisconnectRecovery(t *testing.T) {
	var failMode atomic.Bool
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failMode.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		switch r.URL.Path {
		case "/version":
			_ = json.NewEncoder(w).Encode(map[string]any{"version": "Mihomo-Test-1.19", "meta": true})
		case "/configs":
			_ = json.NewEncoder(w).Encode(map[string]any{"mode": "rule", "tun": map[string]any{"enable": true}})
		case "/proxies":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"proxies": map[string]any{
					"PROXY": map[string]any{"name": "PROXY", "type": "Selector", "now": "Tokyo 01", "all": []string{"Tokyo 01"}},
					"Tokyo 01": map[string]any{
						"name": "Tokyo 01", "type": "Shadowsocks",
						"history": []map[string]any{{"delay": 29}},
					},
				},
			})
		case "/providers/proxies":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"providers": map[string]any{
					"SubAlpha": map[string]any{
						"name": "SubAlpha",
						"proxies": []map[string]any{{"name": "Tokyo 01"}},
						"subscriptionInfo": map[string]any{
							"Upload": 100, "Download": 400, "Total": 1000, "Expire": time.Now().Add(10 * 24 * time.Hour).Unix(),
						},
					},
				},
			})
		case "/connections":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"downloadTotal": 5000, "uploadTotal": 1000, "memory": 42000000,
				"connections": []any{},
			})
		case "/traffic":
			c, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer c.Close()
			for i := 0; i < 5 && !failMode.Load(); i++ {
				_ = c.WriteJSON(map[string]any{"down": 2048000, "up": 512000})
				time.Sleep(80 * time.Millisecond)
			}
		case "/memory":
			c, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer c.Close()
			_ = c.WriteJSON(map[string]any{"inuse": 64000000})
			time.Sleep(400 * time.Millisecond)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	cfgStore, err := config.NewStore(tmp)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = cfgStore.Update(func(c *config.AppConfig) {
		c.Connection.Mode = "manual"
		c.Connection.AutoDiscoverVerge = false
		c.Connection.Endpoint = srv.URL
	})
	dbStore, err := store.Open(filepath.Join(tmp, "traffic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer dbStore.Close()

	col := New(cfgStore, dbStore)
	// Idempotent start guard
	col.Start()
	col.Start()
	defer col.Stop()

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		snap := col.Snapshot()
		if snap.Status == StatusRunning && snap.Proxy.ResolvedNode == "Tokyo 01" && snap.DownSpeed == 2048000 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	snap := col.Snapshot()
	if snap.Status != StatusRunning || snap.Proxy.ResolvedNode != "Tokyo 01" || snap.Proxy.LatencyMs != 29 {
		t.Fatalf("expected running snapshot with Tokyo 01 (29ms), got %+v", snap)
	}
	if snap.Subscription.Name != "SubAlpha" || snap.Subscription.UsagePercent != 50.0 {
		t.Fatalf("expected SubAlpha 50%%, got %+v", snap.Subscription)
	}

	// Simulate core disconnect -> must mark stale & reconnecting without crashing
	failMode.Store(true)
	col.TriggerReconnect()
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		s := col.Snapshot()
		if s.Stale && s.DownSpeed == 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !col.Snapshot().Stale {
		t.Fatalf("expected stale=true after disconnect")
	}

	// Recover -> must reconnect automatically
	failMode.Store(false)
	col.TriggerReconnect()
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		if col.Snapshot().Status == StatusRunning && !col.Snapshot().Stale {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if col.Snapshot().Status != StatusRunning || col.Snapshot().Stale {
		t.Fatalf("expected recovery to running, got %+v", col.Snapshot())
	}
}
