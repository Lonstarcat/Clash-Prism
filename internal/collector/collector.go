package collector

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/clash-prism/clash-prism/internal/config"
	"github.com/clash-prism/clash-prism/internal/mihomo"
	"github.com/clash-prism/clash-prism/internal/store"
)

type ConnectionState string

const (
	StatusConnecting   ConnectionState = "connecting"
	StatusRunning      ConnectionState = "running"
	StatusReconnecting ConnectionState = "reconnecting"
	StatusDisconnected ConnectionState = "disconnected"
	StatusUnauthorized ConnectionState = "unauthorized"
	StatusStale        ConnectionState = "stale"
	StatusUnsupported  ConnectionState = "unsupported"
)

// LiveConnectionRow is a lean live connection projection for the Dashboard.
type LiveConnectionRow struct {
	ID       string   `json:"id"`
	AppName  string   `json:"appName"`
	Host     string   `json:"host"`
	Network  string   `json:"network"`
	Rule     string   `json:"rule"`
	Chains   []string `json:"chains"`
	Download int64    `json:"download"`
	Upload   int64    `json:"upload"`
	Start    string   `json:"start"`
}

// MonitorSnapshot is the single unified data model shared by Minimal, Compact, Full,
// Dashboard, and System Tray — guaranteeing zero duplicate collection.
type MonitorSnapshot struct {
	Status                 ConnectionState             `json:"status"`
	Stale                  bool                        `json:"stale"`
	LastUpdatedAt          int64                       `json:"lastUpdatedAt"`
	ErrorMessage           string                      `json:"errorMessage,omitempty"`
	CoreVersion            string                      `json:"coreVersion"`
	Endpoint               string                      `json:"endpoint"`
	DownSpeed              int64                       `json:"downSpeed"`
	UpSpeed                int64                       `json:"upSpeed"`
	History                []mihomo.TrafficPoint       `json:"history"`
	ActiveConnections      int                         `json:"activeConnections"`
	MemoryBytes            int64                       `json:"memoryBytes"` // -1 when unavailable
	SessionDownload        int64                       `json:"sessionDownload"`
	SessionUpload          int64                       `json:"sessionUpload"`
	TodayDownload          int64                       `json:"todayDownload"`
	TodayUpload            int64                       `json:"todayUpload"`
	ProxyMode              string                      `json:"proxyMode"` // rule, global, direct, unknown
	TunState               mihomo.TriState             `json:"tunState"`
	SystemProxyState       mihomo.TriState             `json:"systemProxyState"`
	Proxy                  mihomo.ProxyStatus          `json:"proxy"`
	Subscription           mihomo.SubscriptionStatus   `json:"subscription"`
	AvailableSubscriptions []mihomo.SubscriptionStatus `json:"availableSubscriptions"`
}

// Collector is the singleton background telemetry engine.
type Collector struct {
	cfgStore *config.Store
	dbStore  *store.Store

	mu              sync.RWMutex
	running         bool
	cancel          context.CancelFunc
	reconnectCh     chan struct{}
	ring            *mihomo.RingBuffer
	snapshot        MonitorSnapshot
	liveConnections []LiveConnectionRow

	// Cached upstream state for zero-reset mode switching & stale marking
	proxies       map[string]mihomo.ProxyNode
	activeNodes   []string
	nodeToSub     map[string]string
	vergeSubs     []mihomo.SubscriptionRaw
	providerSubs  []mihomo.SubscriptionRaw
	vergeSysProxy mihomo.TriState
	vergeTun      mihomo.TriState
	coreTun       mihomo.TriState
	coreMode      string
	lastTrafficAt time.Time
	vergeDir      string
	profilesMtime time.Time
	vergeMtime    time.Time

	onUpdate func(MonitorSnapshot)
}

func New(cfgStore *config.Store, dbStore *store.Store) *Collector {
	return &Collector{
		cfgStore:      cfgStore,
		dbStore:       dbStore,
		reconnectCh:   make(chan struct{}, 1),
		ring:          mihomo.NewRingBuffer(120),
		proxies:       map[string]mihomo.ProxyNode{},
		nodeToSub:     map[string]string{},
		vergeSysProxy: mihomo.StateUnknown,
		vergeTun:      mihomo.StateUnknown,
		coreTun:       mihomo.StateUnknown,
		coreMode:      "unknown",
		snapshot: MonitorSnapshot{
			Status:           StatusConnecting,
			MemoryBytes:      -1,
			ProxyMode:        "unknown",
			TunState:         mihomo.StateUnknown,
			SystemProxyState: mihomo.StateUnknown,
			Proxy:            mihomo.ProxyStatus{LatencyMs: -1},
			Subscription:     mihomo.SubscriptionStatus{Remaining: -1, UsagePercent: -1},
			History:          []mihomo.TrafficPoint{},
		},
	}
}

func (c *Collector) SetOnUpdate(fn func(MonitorSnapshot)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onUpdate = fn
}

// Start launches the singleton collector loop (idempotent: never spawns duplicates).
func (c *Collector) Start() {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.running = true
	c.mu.Unlock()

	go c.supervisorLoop(ctx)
	go c.emitterLoop(ctx)
}

// Stop terminates all collector goroutines and closes active connections cleanly.
func (c *Collector) Stop() {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return
	}
	cancel := c.cancel
	c.running = false
	c.cancel = nil
	c.mu.Unlock()

	if cancel != nil {
		cancel()
	}
}

func (c *Collector) IsRunning() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.running
}

func (c *Collector) TriggerReconnect() {
	select {
	case c.reconnectCh <- struct{}{}:
	default:
	}
}

// RefreshDerived recalculates proxy group & subscription selection immediately
// (e.g., when user picks a different policy group or subscription in Settings).
func (c *Collector) RefreshDerived() MonitorSnapshot {
	c.mu.Lock()
	c.recomputeDerivedLocked(time.Now())
	snap := c.buildSnapshotLocked()
	cb := c.onUpdate
	c.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
	return snap
}

func (c *Collector) Snapshot() MonitorSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.buildSnapshotLocked()
}

func (c *Collector) LiveConnections() []LiveConnectionRow {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]LiveConnectionRow, len(c.liveConnections))
	copy(out, c.liveConnections)
	return out
}

func (c *Collector) resolveEndpoint() (endpoint string, secret string, disc mihomo.DiscoveredVerge) {
	cfg := c.cfgStore.Get()
	if cfg.Connection.AutoDiscoverVerge || cfg.Connection.Mode == "auto" {
		disc = mihomo.DiscoverClashVerge()
	}
	if cfg.Connection.Mode == "manual" && strings.TrimSpace(cfg.Connection.Endpoint) != "" {
		return cfg.Connection.Endpoint, cfg.Connection.Secret, disc
	}
	if disc.Found && disc.Endpoint != "" {
		return disc.Endpoint, disc.Secret, disc
	}
	if strings.TrimSpace(cfg.Connection.Endpoint) != "" {
		return cfg.Connection.Endpoint, cfg.Connection.Secret, disc
	}
	return "http://127.0.0.1:9097", cfg.Connection.Secret, disc
}

func (c *Collector) TestEndpoint(endpoint, secret string) (string, error) {
	cli := mihomo.NewClient(endpoint, secret)
	defer cli.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	v, err := cli.GetVersion(ctx)
	if err != nil {
		return "", err
	}
	return v.Version, nil
}

func (c *Collector) supervisorLoop(ctx context.Context) {
	backoff := time.Second
	const maxBackoff = 15 * time.Second
	wasConnected := false

	for {
		if ctx.Err() != nil {
			return
		}

		ep, secret, disc := c.resolveEndpoint()
		c.applyDiscovery(disc, ep)

		c.setStatus(func() ConnectionState {
			if wasConnected {
				return StatusReconnecting
			}
			return StatusConnecting
		}(), "", wasConnected)

		cli := mihomo.NewClient(ep, secret)
		vCtx, vCancel := context.WithTimeout(ctx, 4*time.Second)
		ver, err := cli.GetVersion(vCtx)
		vCancel()

		if err != nil {
			cli.Close()
			if errors.Is(err, mihomo.ErrUnauthorized) {
				c.setStatus(StatusUnauthorized, "Authentication failed: check controller secret", true)
			} else if wasConnected {
				c.setStatus(StatusReconnecting, "Mihomo disconnected — retrying", true)
			} else {
				c.setStatus(StatusDisconnected, "Mihomo / Clash Verge Rev not reachable", true)
			}
			// Record an invalid gap point so chart shows disconnection honestly
			c.ring.Push(mihomo.TrafficPoint{Timestamp: time.Now().Unix(), Down: 0, Up: 0, Valid: false})
			c.zeroSpeedsLocked()

			select {
			case <-ctx.Done():
				return
			case <-c.reconnectCh:
				backoff = time.Second
			case <-time.After(backoff):
				if backoff < maxBackoff {
					backoff *= 2
					if backoff > maxBackoff {
						backoff = maxBackoff
					}
				}
			}
			continue
		}

		// Connected successfully!
		wasConnected = true
		backoff = time.Second
		c.mu.Lock()
		c.snapshot.CoreVersion = ver.Version
		c.snapshot.Endpoint = mihomo.RedactEndpoint(ep)
		c.snapshot.Status = StatusRunning
		c.snapshot.Stale = false
		c.snapshot.ErrorMessage = ""
		c.mu.Unlock()

		// Run session until error or reconnect requested
		sessCtx, sessCancel := context.WithCancel(ctx)
		go func() {
			select {
			case <-c.reconnectCh:
				sessCancel()
			case <-sessCtx.Done():
			}
		}()

		err = c.runSession(sessCtx, cli)
		sessCancel()
		cli.Close()

		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, mihomo.ErrUnauthorized) {
			c.setStatus(StatusUnauthorized, "Controller secret rejected", true)
		} else {
			c.setStatus(StatusReconnecting, "Connection lost — reconnecting", true)
		}
		c.zeroSpeedsLocked()
		c.ring.Push(mihomo.TrafficPoint{Timestamp: time.Now().Unix(), Down: 0, Up: 0, Valid: false})

		select {
		case <-ctx.Done():
			return
		case <-c.reconnectCh:
			backoff = time.Second
		case <-time.After(backoff):
			if backoff < maxBackoff {
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			}
		}
	}
}

func (c *Collector) runSession(ctx context.Context, cli *mihomo.Client) error {
	// Initial metadata fetch immediately on connect
	c.pollConfigs(ctx, cli)
	c.pollProxies(ctx, cli)
	c.pollProviders(ctx, cli)
	c.pollConnections(ctx, cli)

	errCh := make(chan error, 2)

	// 1. Real-time /traffic WebSocket stream (1s ticks from Mihomo)
	go func() {
		errCh <- cli.StreamTraffic(ctx, func(sample mihomo.TrafficSample) {
			now := time.Now()
			c.mu.Lock()
			c.snapshot.DownSpeed = sample.Down
			c.snapshot.UpSpeed = sample.Up
			c.snapshot.Status = StatusRunning
			c.snapshot.Stale = false
			c.snapshot.LastUpdatedAt = now.Unix()
			c.lastTrafficAt = now
			c.ring.Push(mihomo.TrafficPoint{
				Timestamp: now.Unix(),
				Down:      sample.Down,
				Up:        sample.Up,
				Valid:     true,
			})
			c.mu.Unlock()
		})
	}()

	// 2. Real-time /memory WebSocket stream (optional — gracefully degrades if unsupported)
	go func() {
		for ctx.Err() == nil {
			err := cli.StreamMemory(ctx, func(sample mihomo.MemorySample) {
				c.mu.Lock()
				if sample.Inuse > 0 {
					c.snapshot.MemoryBytes = sample.Inuse
				}
				c.mu.Unlock()
			})
			if errors.Is(err, mihomo.ErrUnsupported) || ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
			}
		}
	}()

	// 3. Periodic pollers for connections (2s), proxies/configs (4s), providers/verge (15s)
	connTicker := time.NewTicker(2 * time.Second)
	metaTicker := time.NewTicker(4 * time.Second)
	subTicker := time.NewTicker(15 * time.Second)
	defer connTicker.Stop()
	defer metaTicker.Stop()
	defer subTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errCh:
			return err
		case <-connTicker.C:
			if err := c.pollConnections(ctx, cli); errors.Is(err, mihomo.ErrUnauthorized) {
				return err
			}
			// Fast mtime check on Clash Verge Rev profiles.yaml & verge.yaml so subscription refreshes sync immediately.
			c.checkVergeFilesChanged(cli.Endpoint())
		case <-metaTicker.C:
			c.pollConfigs(ctx, cli)
			c.pollProxies(ctx, cli)
			c.pollSystemProxy()
		case <-subTicker.C:
			c.pollProviders(ctx, cli)
			if c.cfgStore.Get().Connection.AutoDiscoverVerge {
				disc := mihomo.DiscoverClashVerge()
				c.applyDiscovery(disc, cli.Endpoint())
			}
		}
	}
}

func (c *Collector) pollConfigs(ctx context.Context, cli *mihomo.Client) {
	pCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cfg, err := cli.GetConfigs(pCtx)
	if err != nil {
		return
	}
	c.mu.Lock()
	if m := strings.ToLower(strings.TrimSpace(cfg.Mode)); m != "" {
		c.coreMode = m
	}
	if cfg.Tun != nil {
		if cfg.Tun.Enable {
			c.coreTun = mihomo.StateOn
		} else {
			c.coreTun = mihomo.StateOff
		}
	}
	c.recomputeDerivedLocked(time.Now())
	c.mu.Unlock()
}

func (c *Collector) pollProxies(ctx context.Context, cli *mihomo.Client) {
	pCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	proxies, err := cli.GetProxies(pCtx)
	if err != nil {
		return
	}
	c.mu.Lock()
	c.proxies = proxies
	c.recomputeDerivedLocked(time.Now())
	c.mu.Unlock()
}

func (c *Collector) pollProviders(ctx context.Context, cli *mihomo.Client) {
	pCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	providers, err := cli.GetProviders(pCtx)
	if err != nil {
		return
	}
	var subs []mihomo.SubscriptionRaw
	nodeMap := map[string]string{}
	for name, prov := range providers {
		// Skip Mihomo's synthetic "Compatible" inline proxy-group wrappers unless they actually carry SubscriptionInfo.
		if strings.EqualFold(prov.VehicleType, "Compatible") && prov.SubscriptionInfo == nil {
			continue
		}
		if name == "default" && prov.SubscriptionInfo == nil {
			continue
		}
		nodeNames := make([]string, 0, len(prov.Proxies))
		for _, p := range prov.Proxies {
			nodeNames = append(nodeNames, p.Name)
			nodeMap[p.Name] = name
		}
		sr := mihomo.SubscriptionRaw{
			ID:     "provider:" + name,
			Name:   name,
			Source: "provider",
			Nodes:  nodeNames,
		}
		if prov.SubscriptionInfo != nil {
			si := prov.SubscriptionInfo
			sr.HasUsage = si.Total > 0 || si.Upload > 0 || si.Download > 0
			sr.Upload = si.Upload
			sr.Download = si.Download
			sr.Total = si.Total
			sr.Expire = si.Expire
		}
		subs = append(subs, sr)
	}
	c.mu.Lock()
	c.providerSubs = subs
	c.nodeToSub = nodeMap
	c.recomputeDerivedLocked(time.Now())
	c.mu.Unlock()
}

func (c *Collector) pollConnections(ctx context.Context, cli *mihomo.Client) error {
	pCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	snap, err := cli.GetConnections(pCtx)
	if err != nil {
		return err
	}

	now := time.Now()
	c.mu.RLock()
	nodeToSub := make(map[string]string, len(c.nodeToSub))
	for k, v := range c.nodeToSub {
		nodeToSub[k] = v
	}
	c.mu.RUnlock()

	if c.dbStore != nil {
		_ = c.dbStore.IngestConnections(snap.Connections, nodeToSub, now)
	}

	todayDown, todayUp := int64(0), int64(0)
	if c.dbStore != nil {
		todayDown, todayUp = c.dbStore.TodayTotals(now)
	}

	activeNodes := store.ActiveOutboundNodes(snap.Connections)
	liveRows := make([]LiveConnectionRow, 0, len(snap.Connections))
	for _, conn := range snap.Connections {
		host := conn.Metadata.Host
		if host == "" {
			host = conn.Metadata.DestinationIP
		}
		app := conn.Metadata.Process
		if app == "" {
			app = "Unknown"
		}
		ruleStr := conn.Rule
		if conn.RulePayload != "" {
			ruleStr = conn.Rule + "(" + conn.RulePayload + ")"
		}
		liveRows = append(liveRows, LiveConnectionRow{
			ID:       conn.ID,
			AppName:  app,
			Host:     host,
			Network:  conn.Metadata.Network,
			Rule:     ruleStr,
			Chains:   conn.Chains,
			Download: conn.Download,
			Upload:   conn.Upload,
			Start:    conn.Start,
		})
	}

	c.mu.Lock()
	c.snapshot.ActiveConnections = len(snap.Connections)
	c.snapshot.SessionDownload = snap.DownloadTotal
	c.snapshot.SessionUpload = snap.UploadTotal
	c.snapshot.TodayDownload = todayDown
	c.snapshot.TodayUpload = todayUp
	if snap.Memory > 0 && c.snapshot.MemoryBytes <= 0 {
		c.snapshot.MemoryBytes = snap.Memory
	}
	c.activeNodes = activeNodes
	c.liveConnections = liveRows
	c.recomputeDerivedLocked(now)
	c.mu.Unlock()
	return nil
}

func (c *Collector) pollSystemProxy() {
	osState := mihomo.DetectOSSystemProxy()
	c.mu.Lock()
	if osState != mihomo.StateUnknown {
		c.snapshot.SystemProxyState = osState
	} else if c.vergeSysProxy != mihomo.StateUnknown {
		c.snapshot.SystemProxyState = c.vergeSysProxy
	}
	c.mu.Unlock()
}

func (c *Collector) applyDiscovery(disc mihomo.DiscoveredVerge, ep string) {
	osProxy := mihomo.DetectOSSystemProxy()
	var pMtime, vMtime time.Time
	if disc.ConfigDir != "" {
		if st, err := os.Stat(filepath.Join(disc.ConfigDir, "profiles.yaml")); err == nil {
			pMtime = st.ModTime()
		}
		if st, err := os.Stat(filepath.Join(disc.ConfigDir, "verge.yaml")); err == nil {
			vMtime = st.ModTime()
		}
	}
	c.mu.Lock()
	c.snapshot.Endpoint = mihomo.RedactEndpoint(ep)
	c.vergeSubs = disc.Subscriptions
	c.vergeSysProxy = disc.SystemProxyState
	c.vergeTun = disc.TunState
	if disc.ConfigDir != "" {
		c.vergeDir = disc.ConfigDir
		c.profilesMtime = pMtime
		c.vergeMtime = vMtime
	}
	if osProxy != mihomo.StateUnknown {
		c.snapshot.SystemProxyState = osProxy
	} else {
		c.snapshot.SystemProxyState = disc.SystemProxyState
	}
	c.recomputeDerivedLocked(time.Now())
	c.mu.Unlock()
}

// checkVergeFilesChanged detects Clash Verge Rev subscription/profile updates in real time
// by comparing profiles.yaml and verge.yaml mtimes, and immediately reloads & pushes updated quotas.
func (c *Collector) checkVergeFilesChanged(ep string) {
	if !c.cfgStore.Get().Connection.AutoDiscoverVerge {
		return
	}
	c.mu.RLock()
	dir := c.vergeDir
	prevP := c.profilesMtime
	prevV := c.vergeMtime
	c.mu.RUnlock()

	if dir == "" {
		return
	}
	changed := false
	if st, err := os.Stat(filepath.Join(dir, "profiles.yaml")); err == nil {
		if !st.ModTime().Equal(prevP) {
			changed = true
		}
	}
	if st, err := os.Stat(filepath.Join(dir, "verge.yaml")); err == nil {
		if !st.ModTime().Equal(prevV) {
			changed = true
		}
	}
	if !changed {
		return
	}
	disc := mihomo.DiscoverClashVerge()
	c.applyDiscovery(disc, ep)
	c.mu.RLock()
	cb := c.onUpdate
	snap := c.buildSnapshotLocked()
	c.mu.RUnlock()
	if cb != nil {
		cb(snap)
	}
}

func (c *Collector) setStatus(status ConnectionState, msg string, stale bool) {
	c.mu.Lock()
	c.snapshot.Status = status
	c.snapshot.ErrorMessage = msg
	c.snapshot.Stale = stale
	c.mu.Unlock()
}

func (c *Collector) zeroSpeedsLocked() {
	c.mu.Lock()
	c.snapshot.DownSpeed = 0
	c.snapshot.UpSpeed = 0
	c.mu.Unlock()
}

func (c *Collector) recomputeDerivedLocked(now time.Time) {
	cfg := c.cfgStore.Get()

	// Proxy mode
	if c.coreMode != "" {
		c.snapshot.ProxyMode = c.coreMode
	}

	// TUN state: prefer Mihomo live /configs value, fall back to Verge config
	if c.coreTun != mihomo.StateUnknown {
		c.snapshot.TunState = c.coreTun
	} else {
		c.snapshot.TunState = c.vergeTun
	}

	// Proxy group resolution
	c.snapshot.Proxy = mihomo.ResolveProxy(
		c.proxies,
		cfg.Monitor.SelectedProxyGroup,
		c.snapshot.ProxyMode,
		c.activeNodes,
	)

	// Merge subscriptions: Verge profiles + Mihomo providers (dedup by name)
	merged := make([]mihomo.SubscriptionRaw, 0, len(c.vergeSubs)+len(c.providerSubs))
	seen := map[string]bool{}
	for _, s := range c.vergeSubs {
		seen[s.Name] = true
		merged = append(merged, s)
	}
	for _, s := range c.providerSubs {
		if !seen[s.Name] {
			merged = append(merged, s)
		}
	}
	selectedSub, allSubs := mihomo.SelectSubscription(
		merged,
		cfg.Monitor.SelectedSubscription,
		c.snapshot.Proxy.ResolvedNode,
		now,
	)
	c.snapshot.Subscription = selectedSub
	c.snapshot.AvailableSubscriptions = allSubs
}

func (c *Collector) buildSnapshotLocked() MonitorSnapshot {
	cfg := c.cfgStore.Get()
	snap := c.snapshot
	snap.History = c.ring.Last(cfg.Monitor.ChartHistorySeconds)
	if snap.Status == StatusRunning && !c.lastTrafficAt.IsZero() && time.Since(c.lastTrafficAt) > 6*time.Second {
		snap.Stale = true
		snap.Status = StatusStale
	}
	return snap
}

func (c *Collector) emitterLoop(ctx context.Context) {
	for {
		interval := time.Duration(c.cfgStore.Get().Monitor.RefreshInterval) * time.Millisecond
		if interval < 500*time.Millisecond {
			interval = time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
			c.mu.RLock()
			cb := c.onUpdate
			snap := c.buildSnapshotLocked()
			c.mu.RUnlock()
			if cb != nil {
				cb(snap)
			}
		}
	}
}
