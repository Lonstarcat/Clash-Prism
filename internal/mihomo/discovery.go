package mihomo

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

type TriState string

const (
	StateOn      TriState = "on"
	StateOff     TriState = "off"
	StateUnknown TriState = "unknown"
)

// DiscoveredVerge holds read-only information discovered from Clash Verge Rev config files.
type DiscoveredVerge struct {
	Found            bool
	ConfigDir        string
	Endpoint         string // http://127.0.0.1:9097 or unix:///tmp/verge/verge-mihomo.sock
	Secret           string
	SystemProxyState TriState
	TunState         TriState
	Subscriptions    []SubscriptionRaw
	ActiveProfileUID string
}

type vergeYAML struct {
	EnableSystemProxy *bool  `yaml:"enable_system_proxy"`
	EnableTunMode     *bool  `yaml:"enable_tun_mode"`
	VergeMixedPort    int    `yaml:"verge_mixed_port"`
	ExternalCtrl      string `yaml:"clash_core"`
}

type clashConfigYAML struct {
	ExternalController     string `yaml:"external-controller"`
	ExternalControllerUnix string `yaml:"external-controller-unix"`
	ExternalControllerPipe string `yaml:"external-controller-pipe"`
	Secret                 string `yaml:"secret"`
	Mode                   string `yaml:"mode"`
	Tun                    *struct {
		Enable *bool `yaml:"enable"`
	} `yaml:"tun"`
}

type profilesYAML struct {
	Current string            `yaml:"current"`
	Items   []profileItemYAML `yaml:"items"`
}

type profileItemYAML struct {
	UID   string `yaml:"uid"`
	Type  string `yaml:"type"`
	Name  string `yaml:"name"`
	Extra *struct {
		Upload   int64 `yaml:"upload"`
		Download int64 `yaml:"download"`
		Total    int64 `yaml:"total"`
		Expire   int64 `yaml:"expire"`
	} `yaml:"extra"`
}

func vergeCandidateDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	switch runtime.GOOS {
	case "darwin":
		return []string{
			filepath.Join(home, "Library", "Application Support", "io.github.clash-verge-rev.clash-verge-rev"),
			filepath.Join(home, "Library", "Application Support", "clash-verge"),
		}
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = filepath.Join(home, "AppData", "Roaming")
		}
		return []string{
			filepath.Join(appData, "io.github.clash-verge-rev.clash-verge-rev"),
			filepath.Join(appData, "clash-verge"),
		}
	default:
		dataHome := os.Getenv("XDG_DATA_HOME")
		if dataHome == "" {
			dataHome = filepath.Join(home, ".local", "share")
		}
		return []string{
			filepath.Join(dataHome, "io.github.clash-verge-rev.clash-verge-rev"),
			filepath.Join(home, ".config", "clash-verge"),
		}
	}
}

// DiscoverClashVerge performs a strictly read-only inspection of Clash Verge Rev's
// configuration directory. It never writes, locks, or logs sensitive URLs/secrets.
func DiscoverClashVerge() DiscoveredVerge {
	res := DiscoveredVerge{
		SystemProxyState: StateUnknown,
		TunState:         StateUnknown,
	}

	var dir string
	for _, cand := range vergeCandidateDirs() {
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			dir = cand
			break
		}
	}
	if dir == "" {
		// Still check well-known unix socket on macOS/Linux even if dir is custom.
		if runtime.GOOS != "windows" {
			if _, err := os.Stat("/tmp/verge/verge-mihomo.sock"); err == nil {
				res.Found = true
				res.Endpoint = "unix:///tmp/verge/verge-mihomo.sock"
			}
		}
		return res
	}

	res.Found = true
	res.ConfigDir = dir

	// 1. Read verge.yaml (system proxy & tun toggles)
	if raw, err := os.ReadFile(filepath.Join(dir, "verge.yaml")); err == nil {
		var vy vergeYAML
		if yaml.Unmarshal(raw, &vy) == nil {
			if vy.EnableSystemProxy != nil {
				if *vy.EnableSystemProxy {
					res.SystemProxyState = StateOn
				} else {
					res.SystemProxyState = StateOff
				}
			}
			if vy.EnableTunMode != nil {
				if *vy.EnableTunMode {
					res.TunState = StateOn
				} else {
					res.TunState = StateOff
				}
			}
		}
	}

	// 2. Read clash-verge.yaml / config.yaml for external-controller & secret
	for _, fname := range []string{"clash-verge.yaml", "config.yaml"} {
		raw, err := os.ReadFile(filepath.Join(dir, fname))
		if err != nil {
			continue
		}
		var cy clashConfigYAML
		if yaml.Unmarshal(raw, &cy) != nil {
			continue
		}
		if res.Secret == "" && cy.Secret != "" {
			res.Secret = cy.Secret
		}
		if res.Endpoint == "" {
			if ep := normalizeControllerEndpoint(cy.ExternalController); ep != "" {
				res.Endpoint = ep
			} else if cy.ExternalControllerUnix != "" && runtime.GOOS != "windows" {
				if _, err := os.Stat(cy.ExternalControllerUnix); err == nil {
					res.Endpoint = "unix://" + cy.ExternalControllerUnix
				}
			} else if cy.ExternalControllerPipe != "" && runtime.GOOS == "windows" {
				res.Endpoint = "pipe://" + cy.ExternalControllerPipe
			}
		}
		if res.TunState == StateUnknown && cy.Tun != nil && cy.Tun.Enable != nil {
			if *cy.Tun.Enable {
				res.TunState = StateOn
			} else {
				res.TunState = StateOff
			}
		}
	}

	// Prefer Unix socket on macOS if TCP controller wasn't set and socket exists
	if res.Endpoint == "" && runtime.GOOS != "windows" {
		if _, err := os.Stat("/tmp/verge/verge-mihomo.sock"); err == nil {
			res.Endpoint = "unix:///tmp/verge/verge-mihomo.sock"
		}
	}
	if res.Endpoint == "" && runtime.GOOS == "windows" {
		res.Endpoint = "http://127.0.0.1:9097"
	}

	// 3. Read profiles.yaml for subscription names & Subscription-Userinfo quotas (never reading/logging URLs)
	if raw, err := os.ReadFile(filepath.Join(dir, "profiles.yaml")); err == nil {
		var py profilesYAML
		if yaml.Unmarshal(raw, &py) == nil {
			res.ActiveProfileUID = py.Current
			for _, item := range py.Items {
				if item.Type != "remote" && item.Type != "local" {
					continue
				}
				name := strings.TrimSpace(item.Name)
				if name == "" {
					continue
				}
				sub := SubscriptionRaw{
					ID:     item.UID,
					Name:   name,
					Source: "verge-profile",
					Active: item.UID != "" && item.UID == py.Current,
				}
				if item.Extra != nil && (item.Extra.Total > 0 || item.Extra.Upload > 0 || item.Extra.Download > 0 || item.Extra.Expire > 0) {
					sub.HasUsage = item.Extra.Total > 0 || item.Extra.Upload > 0 || item.Extra.Download > 0
					sub.Upload = item.Extra.Upload
					sub.Download = item.Extra.Download
					sub.Total = item.Extra.Total
					sub.Expire = item.Extra.Expire
				}
				res.Subscriptions = append(res.Subscriptions, sub)
			}
		}
	}

	return res
}

// normalizeControllerEndpoint safely converts Clash external-controller formats
// (e.g. ":9097", "127.0.0.1:9097", "0.0.0.0:9090", "http://127.0.0.1:9097")
// into a loopback HTTP URL. Never binds or exposes LAN/public interfaces.
func normalizeControllerEndpoint(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "unix://") || strings.HasPrefix(s, "pipe://") {
		return s
	}
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return strings.TrimRight(s, "/")
	}
	if strings.HasPrefix(s, ":") {
		return "http://127.0.0.1" + s
	}
	if strings.HasPrefix(s, "0.0.0.0:") {
		return "http://127.0.0.1:" + strings.TrimPrefix(s, "0.0.0.0:")
	}
	if strings.HasPrefix(s, "[::]:") {
		return "http://127.0.0.1:" + strings.TrimPrefix(s, "[::]:")
	}
	return "http://" + strings.TrimRight(s, "/")
}

// RedactEndpoint returns a log-safe endpoint string without credentials.
func RedactEndpoint(ep string) string {
	ep = strings.TrimSpace(ep)
	if ep == "" {
		return ""
	}
	// Strip any userinfo@ if present
	if idx := strings.Index(ep, "://"); idx != -1 {
		scheme := ep[:idx+3]
		rest := ep[idx+3:]
		if at := strings.Index(rest, "@"); at != -1 {
			rest = rest[at+1:]
		}
		return scheme + rest
	}
	return ep
}
