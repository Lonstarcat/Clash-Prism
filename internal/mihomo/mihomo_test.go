package mihomo

import (
	"testing"
	"time"
)

func TestResolveNestedAndDynamicProxies(t *testing.T) {
	proxies := map[string]ProxyNode{
		"PROXY": {
			Name: "PROXY",
			Type: "Selector",
			Now:  "Auto Select",
			All:  []string{"Auto Select", "DIRECT"},
		},
		"Auto Select": {
			Name: "Auto Select",
			Type: "URLTest",
			Now:  "HK 01",
			All:  []string{"HK 01", "JP 02"},
		},
		"HK 01": {
			Name: "HK 01",
			Type: "Shadowsocks",
			History: []ProxyDelayEntry{
				{Delay: 42},
				{Delay: 0}, // failed check after valid check -> should pick latest positive (42)
			},
		},
		"LB": {
			Name: "LB",
			Type: "LoadBalance",
			All:  []string{"HK 01", "JP 02"},
		},
		"CycleA": {
			Name: "CycleA",
			Type: "Selector",
			Now:  "CycleB",
		},
		"CycleB": {
			Name: "CycleB",
			Type: "Selector",
			Now:  "CycleA",
		},
		"NoDelayNode": {
			Name: "NoDelayNode",
			Type: "VMess",
		},
		"NoDelayGroup": {
			Name: "NoDelayGroup",
			Type: "Selector",
			Now:  "NoDelayNode",
		},
	}

	// Nested Selector -> URLTest -> Leaf
	st := ResolveProxy(proxies, "auto", "rule", []string{"HK 01"})
	if st.SelectedGroup != "PROXY" || st.ResolvedNode != "HK 01" {
		t.Fatalf("unexpected resolution: %+v", st)
	}
	if !st.LatencyAvailable || st.LatencyMs != 42 {
		t.Fatalf("expected latency 42ms, got avail=%v ms=%d", st.LatencyAvailable, st.LatencyMs)
	}
	if len(st.Chain) != 3 {
		t.Fatalf("expected 3-step chain, got %v", st.Chain)
	}

	// LoadBalance dynamic handling
	lb := ResolveProxy(proxies, "LB", "rule", []string{"HK 01", "JP 02"})
	if !lb.IsDynamic || lb.ResolvedNode != "HK 01" {
		t.Fatalf("expected dynamic LB resolving to active node, got %+v", lb)
	}

	// Cycle protection must never infinite-loop
	cyc := ResolveProxy(proxies, "CycleA", "rule", nil)
	if cyc.ResolvedNode == "" {
		t.Fatalf("expected safe cycle termination")
	}

	// Missing latency must NEVER be faked as 0ms
	nd := ResolveProxy(proxies, "NoDelayGroup", "rule", nil)
	if nd.LatencyAvailable || nd.LatencyMs != -1 {
		t.Fatalf("expected unavailable latency (-1), got avail=%v ms=%d", nd.LatencyAvailable, nd.LatencyMs)
	}

	// Direct mode
	dir := ResolveProxy(proxies, "auto", "direct", nil)
	if !dir.IsDirect || dir.ResolvedNode != "DIRECT" {
		t.Fatalf("expected DIRECT in direct mode, got %+v", dir)
	}
}

func TestSubscriptionCalculationsAndEdgeCases(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

	// Normal subscription
	normal := ComputeSubscription(SubscriptionRaw{
		ID:       "sub1",
		Name:     "Provider A",
		Source:   "verge-profile",
		HasUsage: true,
		Upload:   28 * 1024 * 1024 * 1024,
		Download: 100 * 1024 * 1024 * 1024,
		Total:    500 * 1024 * 1024 * 1024,
		Expire:   now.Add(30 * 24 * time.Hour).Unix(),
	}, now)
	if normal.Used != 128*1024*1024*1024 {
		t.Fatalf("unexpected used: %d", normal.Used)
	}
	if normal.Remaining != 372*1024*1024*1024 {
		t.Fatalf("unexpected remaining: %d", normal.Remaining)
	}
	if normal.UsagePercent != 25.6 || normal.IsExpired || normal.DaysRemaining != 30 {
		t.Fatalf("unexpected computed fields: %+v", normal)
	}

	// Over-quota + expired subscription
	over := ComputeSubscription(SubscriptionRaw{
		ID:       "sub2",
		Name:     "Expired Sub",
		HasUsage: true,
		Upload:   60,
		Download: 60,
		Total:    100,
		Expire:   now.Add(-48 * time.Hour).Unix(),
	}, now)
	if !over.OverQuota || over.Remaining != 0 || !over.IsExpired {
		t.Fatalf("expected overQuota=true remaining=0 expired=true, got %+v", over)
	}

	// Unlimited plan (HasUsage=true, Total=0)
	unlim := ComputeSubscription(SubscriptionRaw{
		ID:       "sub3",
		Name:     "Unlimited Plan",
		HasUsage: true,
		Upload:   1000,
		Download: 5000,
		Total:    0,
	}, now)
	if !unlim.IsUnlimited || unlim.UsagePercent != -1 || unlim.Remaining != -1 {
		t.Fatalf("expected unlimited plan markers, got %+v", unlim)
	}

	// Missing Subscription-Userinfo (never fake 0%)
	missing := ComputeSubscription(SubscriptionRaw{
		ID:       "sub4",
		Name:     "Local Profile",
		HasUsage: false,
	}, now)
	if missing.HasQuota || missing.UsagePercent != -1 || missing.HasExpiry {
		t.Fatalf("expected unknown quota markers, got %+v", missing)
	}

	// Active Clash Verge Rev profile MUST win over Mihomo synthetic provider even when provider contains resolvedNode!
	sel, _ := SelectSubscription([]SubscriptionRaw{
		{
			ID:       "provider:Proxies",
			Name:     "Proxies",
			Source:   "provider",
			HasUsage: false,
			Nodes:    []string{"US Node 1"},
		},
		{
			ID:       "verge-active",
			Name:     "Flower_SS.yaml",
			Source:   "verge-profile",
			Active:   true,
			HasUsage: true,
			Upload:   4716204866,
			Download: 81245244948,
			Total:    161061273600,
			Expire:   1809705600,
		},
	}, "auto", "US Node 1", now)
	if sel.Name != "Flower_SS.yaml" || !sel.HasQuota || sel.Total != 161061273600 {
		t.Fatalf("expected active Verge profile Flower_SS.yaml to win over synthetic provider, got %+v", sel)
	}
}

func TestRingBufferBoundedWindow(t *testing.T) {
	rb := NewRingBuffer(5)
	for i := 1; i <= 8; i++ {
		rb.Push(TrafficPoint{Timestamp: int64(i), Down: int64(i * 100), Up: int64(i * 10), Valid: true})
	}
	if rb.Len() != 5 {
		t.Fatalf("expected bounded len 5, got %d", rb.Len())
	}
	last3 := rb.Last(3)
	if len(last3) != 3 || last3[0].Timestamp != 6 || last3[2].Timestamp != 8 {
		t.Fatalf("unexpected chronological slice: %+v", last3)
	}
}

func TestEndpointRedactionAndNormalization(t *testing.T) {
	if got := normalizeControllerEndpoint(":9097"); got != "http://127.0.0.1:9097" {
		t.Fatalf("got %q", got)
	}
	if got := normalizeControllerEndpoint("0.0.0.0:9090"); got != "http://127.0.0.1:9090" {
		t.Fatalf("got %q", got)
	}
	if got := RedactEndpoint("http://user:supersecret@127.0.0.1:9097"); got != "http://127.0.0.1:9097" {
		t.Fatalf("secret leaked in redacted endpoint: %q", got)
	}
}
