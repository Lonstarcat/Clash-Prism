package mihomo

import (
	"sort"
	"strings"
)

// ProxyDelayEntry mirrors Mihomo /proxies history item.
type ProxyDelayEntry struct {
	Time  string `json:"time"`
	Delay int    `json:"delay"`
}

// ProxyNode mirrors a single entry in Mihomo /proxies response.
type ProxyNode struct {
	Name    string            `json:"name"`
	Type    string            `json:"type"`
	Now     string            `json:"now"`
	All     []string          `json:"all"`
	Alive   bool              `json:"alive"`
	History []ProxyDelayEntry `json:"history"`
}

// ProxyStatus is the resolved, unambiguous representation for the Monitor UI.
type ProxyStatus struct {
	SelectedGroup    string   `json:"selectedGroup"`    // Group being monitored (e.g. "PROXY", "GLOBAL", "DIRECT")
	GroupType        string   `json:"groupType"`        // Selector, URLTest, Fallback, LoadBalance, Direct, Reject
	ResolvedNode     string   `json:"resolvedNode"`     // Final leaf node name (or "DIRECT" / "Load Balance")
	Chain            []string `json:"chain"`            // Full resolution path: [Group -> SubGroup -> Node]
	LatencyMs        int      `json:"latencyMs"`        // Latest valid positive latency; -1 if unavailable
	LatencyAvailable bool     `json:"latencyAvailable"` // False when no valid delay history exists (never fake 0ms)
	IsDynamic        bool     `json:"isDynamic"`        // True for LoadBalance or multi-node active routing
	IsDirect         bool     `json:"isDirect"`
	IsReject         bool     `json:"isReject"`
	ActiveNodes      []string `json:"activeNodes"`     // Actual outbound nodes observed in active /connections
	AvailableGroups  []string `json:"availableGroups"` // Selectable policy groups for Settings dropdown
}

var preferredGroupNames = []string{
	"PROXY", "Proxy", "Proxies", "节点选择", "代理", "选择节点", "手动选择", "默认代理", "自动选择", "Final", "Match",
}

func isGroupType(t string) bool {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "selector", "urltest", "fallback", "loadbalance", "relay":
		return true
	default:
		return false
	}
}

// ListSelectableGroups returns sorted policy groups from Mihomo /proxies.
func ListSelectableGroups(proxies map[string]ProxyNode) []string {
	var groups []string
	for name, p := range proxies {
		if name == "GLOBAL" {
			continue
		}
		if isGroupType(p.Type) {
			groups = append(groups, name)
		}
	}
	sort.Strings(groups)
	if _, ok := proxies["GLOBAL"]; ok {
		groups = append(groups, "GLOBAL")
	}
	return groups
}

// PickAutoGroup selects the most meaningful policy group based on current proxy mode.
func PickAutoGroup(proxies map[string]ProxyNode, proxyMode string) string {
	mode := strings.ToLower(strings.TrimSpace(proxyMode))
	if mode == "direct" {
		return "DIRECT"
	}
	if mode == "global" {
		if _, ok := proxies["GLOBAL"]; ok {
			return "GLOBAL"
		}
	}

	// Rule mode: prefer common primary Selector groups first.
	for _, candidate := range preferredGroupNames {
		if p, ok := proxies[candidate]; ok && isGroupType(p.Type) {
			return candidate
		}
	}

	// Next, check GLOBAL's `now` if it points to a non-DIRECT/REJECT group.
	if g, ok := proxies["GLOBAL"]; ok && g.Now != "" && g.Now != "DIRECT" && g.Now != "REJECT" {
		if target, ok := proxies[g.Now]; ok && isGroupType(target.Type) {
			return g.Now
		}
	}

	// Otherwise pick the first Selector group (alphabetically), then any group.
	groups := ListSelectableGroups(proxies)
	for _, name := range groups {
		if name == "GLOBAL" {
			continue
		}
		if strings.EqualFold(proxies[name].Type, "Selector") {
			return name
		}
	}
	for _, name := range groups {
		if name != "GLOBAL" {
			return name
		}
	}
	if _, ok := proxies["GLOBAL"]; ok {
		return "GLOBAL"
	}
	return ""
}

// ResolveProxy recursively resolves a policy group to its final node while preventing cycles,
// handling DIRECT/REJECT/URLTest/Fallback/LoadBalance, and preserving actual active nodes.
func ResolveProxy(proxies map[string]ProxyNode, requestedGroup string, proxyMode string, activeNodes []string) ProxyStatus {
	status := ProxyStatus{
		LatencyMs:       -1,
		ActiveNodes:     dedupSorted(activeNodes),
		AvailableGroups: ListSelectableGroups(proxies),
	}

	if len(proxies) == 0 {
		if strings.EqualFold(proxyMode, "direct") {
			status.SelectedGroup = "DIRECT"
			status.GroupType = "Direct"
			status.ResolvedNode = "DIRECT"
			status.IsDirect = true
		}
		return status
	}

	groupName := strings.TrimSpace(requestedGroup)
	if groupName == "" || strings.EqualFold(groupName, "auto") {
		groupName = PickAutoGroup(proxies, proxyMode)
	}
	if strings.EqualFold(groupName, "DIRECT") {
		status.SelectedGroup = "DIRECT"
		status.GroupType = "Direct"
		status.ResolvedNode = "DIRECT"
		status.Chain = []string{"DIRECT"}
		status.IsDirect = true
		return status
	}
	if strings.EqualFold(groupName, "REJECT") || strings.EqualFold(groupName, "REJECT-DROP") {
		status.SelectedGroup = groupName
		status.GroupType = "Reject"
		status.ResolvedNode = groupName
		status.Chain = []string{groupName}
		status.IsReject = true
		return status
	}

	// Fallback to auto if requested group no longer exists in new profile.
	root, ok := proxies[groupName]
	if !ok {
		groupName = PickAutoGroup(proxies, proxyMode)
		root, ok = proxies[groupName]
		if !ok {
			return status
		}
	}

	status.SelectedGroup = groupName
	status.GroupType = root.Type

	visited := map[string]bool{}
	chain := []string{groupName}
	currentName := groupName
	current := root

	for {
		visited[currentName] = true
		lowerType := strings.ToLower(strings.TrimSpace(current.Type))

		if lowerType == "loadbalance" {
			status.IsDynamic = true
			if current.Now != "" {
				status.ResolvedNode = current.Now
				chain = append(chain, current.Now)
			} else if len(status.ActiveNodes) > 0 {
				status.ResolvedNode = status.ActiveNodes[0]
			} else {
				status.ResolvedNode = currentName
			}
			break
		}

		if lowerType == "urltest" || lowerType == "fallback" {
			status.IsDynamic = true
		}

		nextName := strings.TrimSpace(current.Now)
		if nextName == "" {
			status.ResolvedNode = currentName
			break
		}

		if visited[nextName] {
			// Cycle detected — stop safely.
			status.ResolvedNode = currentName
			break
		}

		chain = append(chain, nextName)
		if strings.EqualFold(nextName, "DIRECT") {
			status.ResolvedNode = "DIRECT"
			status.IsDirect = true
			break
		}
		if strings.EqualFold(nextName, "REJECT") || strings.EqualFold(nextName, "REJECT-DROP") {
			status.ResolvedNode = nextName
			status.IsReject = true
			break
		}

		nextNode, exists := proxies[nextName]
		if !exists {
			status.ResolvedNode = nextName
			break
		}
		currentName = nextName
		current = nextNode
		if !isGroupType(current.Type) {
			status.ResolvedNode = currentName
			break
		}
	}

	status.Chain = chain
	if len(status.ActiveNodes) > 1 {
		status.IsDynamic = true
	}

	// Extract latest valid positive latency from resolved leaf node (never fabricate 0ms).
	if leaf, ok := proxies[status.ResolvedNode]; ok {
		if ms, ok := LatestValidDelay(leaf.History); ok {
			status.LatencyMs = ms
			status.LatencyAvailable = true
		}
	}
	return status
}

// LatestValidDelay returns the most recent positive latency (> 0 ms) from Mihomo history.
func LatestValidDelay(history []ProxyDelayEntry) (int, bool) {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Delay > 0 {
			return history[i].Delay, true
		}
	}
	return -1, false
}

func dedupSorted(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(items))
	var out []string
	for _, s := range items {
		s = strings.TrimSpace(s)
		if s == "" || strings.EqualFold(s, "DIRECT") || strings.EqualFold(s, "REJECT") {
			continue
		}
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
