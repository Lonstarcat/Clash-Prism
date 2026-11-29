package mihomo

import (
	"math"
	"time"
)

// SubscriptionRaw represents raw quota fields from Clash Verge Rev profiles.yaml
// or Mihomo /providers/proxies subscriptionInfo.
type SubscriptionRaw struct {
	ID       string
	Name     string
	Source   string // "verge-profile", "provider"
	Active   bool
	HasUsage bool // True when provider/profile actually supplied Subscription-Userinfo
	Upload   int64
	Download int64
	Total    int64 // 0 when missing or unlimited
	Expire   int64 // Unix timestamp seconds; 0 when missing/never
	Nodes    []string
}

// SubscriptionStatus is the normalized subscription telemetry sent to the UI.
// Local traffic stats are NEVER mixed into provider quota fields.
type SubscriptionStatus struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Source        string  `json:"source"`
	Available     bool    `json:"available"`     // False when no subscription could be identified
	HasQuota      bool    `json:"hasQuota"`      // True when provider returned valid usage numbers
	IsUnlimited   bool    `json:"isUnlimited"`   // True when provider indicates unlimited traffic
	Upload        int64   `json:"upload"`        // Provider-reported upload bytes
	Download      int64   `json:"download"`      // Provider-reported download bytes
	Used          int64   `json:"used"`          // Upload + Download
	Total         int64   `json:"total"`         // Provider-reported total quota bytes (0 if unknown/unlimited)
	Remaining     int64   `json:"remaining"`     // max(0, Total - Used), -1 if unknown/unlimited
	UsagePercent  float64 `json:"usagePercent"`  // 0..100+ (exact), -1 if unknown/unlimited
	OverQuota     bool    `json:"overQuota"`     // True when Used > Total
	HasExpiry     bool    `json:"hasExpiry"`     // True when Expire > 0
	ExpireUnix    int64   `json:"expireUnix"`    // Unix seconds
	ExpireDate    string  `json:"expireDate"`    // YYYY-MM-DD or ""
	IsExpired     bool    `json:"isExpired"`     // True when now > ExpireUnix
	DaysRemaining int     `json:"daysRemaining"` // Rounded days remaining (negative if expired), 0 if no expiry
}

// ComputeSubscription computes exact usage, remaining quota, percent, and expiry
// without fabricating missing values or treating unknown as zero.
func ComputeSubscription(raw SubscriptionRaw, now time.Time) SubscriptionStatus {
	st := SubscriptionStatus{
		ID:           raw.ID,
		Name:         raw.Name,
		Source:       raw.Source,
		Available:    raw.Name != "" || raw.ID != "",
		Remaining:    -1,
		UsagePercent: -1,
	}
	if !st.Available {
		return st
	}

	if raw.HasUsage {
		st.HasQuota = true
		up := max64(0, raw.Upload)
		down := max64(0, raw.Download)
		used := up + down
		st.Upload = up
		st.Download = down
		st.Used = used
		st.Total = max64(0, raw.Total)

		if st.Total > 0 {
			rem := st.Total - used
			if rem < 0 {
				rem = 0
				st.OverQuota = true
			}
			st.Remaining = rem
			st.UsagePercent = math.Round((float64(used)/float64(st.Total))*1000) / 10
		} else {
			// Has usage metrics (or explicit userinfo header) but total == 0 -> unlimited / unmetered
			st.IsUnlimited = true
			st.Remaining = -1
			st.UsagePercent = -1
		}
	}

	if raw.Expire > 0 {
		st.HasExpiry = true
		st.ExpireUnix = raw.Expire
		expTime := time.Unix(raw.Expire, 0).Local()
		st.ExpireDate = expTime.Format("2006-01-02")
		diff := expTime.Sub(now)
		st.IsExpired = diff < 0
		st.DaysRemaining = int(math.Floor(diff.Hours() / 24.0))
	}
	return st
}

// SelectSubscription picks the subscription requested by the user or auto-selects
// the active subscription / the one containing the current resolved node.
func SelectSubscription(list []SubscriptionRaw, requested string, resolvedNode string, now time.Time) (SubscriptionStatus, []SubscriptionStatus) {
	computed := make([]SubscriptionStatus, 0, len(list))
	for _, r := range list {
		computed = append(computed, ComputeSubscription(r, now))
	}
	if len(computed) == 0 {
		return SubscriptionStatus{Remaining: -1, UsagePercent: -1}, computed
	}

	// Manual selection by ID or Name
	if requested != "" && requested != "auto" {
		for _, c := range computed {
			if c.ID == requested || c.Name == requested {
				return c, computed
			}
		}
	}

	// Auto: 1. ALWAYS prioritize the active Clash Verge Rev subscription profile first.
	for i, r := range list {
		if r.Source == "verge-profile" && r.Active && computed[i].HasQuota {
			return computed[i], computed
		}
	}
	for i, r := range list {
		if r.Source == "verge-profile" && r.Active {
			return computed[i], computed
		}
	}

	// Auto: 2. Next prefer any Clash Verge Rev profile with quota info.
	for i, r := range list {
		if r.Source == "verge-profile" && computed[i].HasQuota {
			return computed[i], computed
		}
	}

	// Auto: 3. Match external provider containing current resolved node (only if it reports real quota).
	if resolvedNode != "" {
		for i, r := range list {
			if !computed[i].HasQuota {
				continue
			}
			for _, node := range r.Nodes {
				if node == resolvedNode {
					return computed[i], computed
				}
			}
		}
	}

	// Auto: 4. First subscription with quota.
	for _, c := range computed {
		if c.HasQuota {
			return c, computed
		}
	}
	return computed[0], computed
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
