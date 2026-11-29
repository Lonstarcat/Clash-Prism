package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	AppName                     = "Clash Prism"
	AppSlug                     = "clash-prism"
	AppBundleID                 = "dev.clashprism.app"
	AppVersion                  = "0.1.0"
	UpdateRepo                  = "Lonstarcat/Clash-Prism"
	DefaultClickThroughShortcut = "CmdOrCtrl+Alt+P"
	DefaultSnapThreshold        = 18
	ConfigFile                  = "config.json"
	DatabaseFile                = "traffic.db"
	LogFile                     = "clash-prism.log"
)

type MonitorMode string

const (
	ModeMinimal MonitorMode = "minimal"
	ModeCompact MonitorMode = "compact"
	ModeFull    MonitorMode = "full"
)

type ThemeName string

const (
	ThemeObsidian  ThemeName = "obsidian"
	ThemeWarm      ThemeName = "warm"
	ThemeCrystal   ThemeName = "crystal"
	ThemeAlabaster ThemeName = "alabaster"
	ThemeSystem    ThemeName = "system"
)

type AccentName string

const (
	AccentDefault AccentName = "default"
	AccentCobalt  AccentName = "cobalt"
	AccentIris    AccentName = "iris"
	AccentAmber   AccentName = "amber"
	AccentMono    AccentName = "mono"
	AccentPrism   AccentName = "prism"
)

type WindowPos struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type WindowSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type MonitorFields struct {
	ShowLatency        bool `json:"showLatency"`
	ShowSubscription   bool `json:"showSubscription"`
	ShowRemainingQuota bool `json:"showRemainingQuota"`
	ShowRuntimeBadges  bool `json:"showRuntimeBadges"`
	ShowMemory         bool `json:"showMemory"`
	ShowConnections    bool `json:"showConnections"`
	ShowTotals         bool `json:"showTotals"`
	ShowExpiry         bool `json:"showExpiry"`
}

type MonitorConfig struct {
	Enabled              bool          `json:"enabled"`
	Visible              bool          `json:"visible"`
	Mode                 MonitorMode   `json:"mode"`
	Locked               bool          `json:"locked"`
	AlwaysOnTop          bool          `json:"alwaysOnTop"`
	SnapToEdges          bool          `json:"snapToEdges"`
	SnapThreshold        int           `json:"snapThreshold"`
	ClickThrough         bool          `json:"clickThrough"`
	Theme                ThemeName     `json:"theme"`
	DarkTheme            ThemeName     `json:"darkTheme"`
	LightTheme           ThemeName     `json:"lightTheme"`
	AccentColor          AccentName    `json:"accentColor"`
	Opacity              float64       `json:"opacity"`
	Scale                float64       `json:"scale"`
	Position             *WindowPos    `json:"position"`
	Size                 *WindowSize   `json:"size"`
	DisplayID            int64         `json:"displayId"`
	SelectedProxyGroup   string        `json:"selectedProxyGroup"`
	SelectedSubscription string        `json:"selectedSubscription"`
	RefreshInterval      int           `json:"refreshInterval"`
	ChartHistorySeconds  int           `json:"chartHistorySeconds"`
	Fields               MonitorFields `json:"fields"`
}

type ConnectionConfig struct {
	Mode              string `json:"mode"` // "auto" or "manual"
	Endpoint          string `json:"endpoint"`
	Secret            string `json:"secret"`
	AutoDiscoverVerge bool   `json:"autoDiscoverVerge"`
}

type GeneralConfig struct {
	Language      string `json:"language"` // "system", "zh-CN", "en"
	ShowInDock    bool   `json:"showInDock"`
	LaunchAtLogin bool   `json:"launchAtLogin"`
	ShowTraySpeed bool   `json:"showTraySpeed"`
}

type UpdateConfig struct {
	AutoCheck          bool `json:"autoCheck"`
	AutoDownload       bool `json:"autoDownload"`
	IncludePrereleases bool `json:"includePrereleases"`
}

type AppConfig struct {
	SchemaVersion int              `json:"schemaVersion"`
	Monitor       MonitorConfig    `json:"monitor"`
	Connection    ConnectionConfig `json:"connection"`
	General       GeneralConfig    `json:"general"`
	Updates       UpdateConfig     `json:"updates"`
}

func DefaultMonitorFields() MonitorFields {
	return MonitorFields{
		ShowLatency:        true,
		ShowSubscription:   true,
		ShowRemainingQuota: false,
		ShowRuntimeBadges:  true,
		ShowMemory:         true,
		ShowConnections:    true,
		ShowTotals:         true,
		ShowExpiry:         true,
	}
}

func DefaultConfig() AppConfig {
	return AppConfig{
		SchemaVersion: 1,
		Monitor: MonitorConfig{
			Enabled:              true,
			Visible:              true,
			Mode:                 ModeCompact,
			Locked:               false,
			AlwaysOnTop:          true,
			SnapToEdges:          true,
			SnapThreshold:        DefaultSnapThreshold,
			ClickThrough:         false,
			Theme:                ThemeObsidian,
			DarkTheme:            ThemeObsidian,
			LightTheme:           ThemeCrystal,
			AccentColor:          AccentDefault,
			Opacity:              1.0,
			Scale:                1.0,
			Position:             nil,
			Size:                 nil,
			DisplayID:            0,
			SelectedProxyGroup:   "auto",
			SelectedSubscription: "auto",
			RefreshInterval:      1000,
			ChartHistorySeconds:  60,
			Fields:               DefaultMonitorFields(),
		},
		Connection: ConnectionConfig{
			Mode:              "auto",
			Endpoint:          "http://127.0.0.1:9097",
			Secret:            "",
			AutoDiscoverVerge: true,
		},
		General: GeneralConfig{
			Language:      "system",
			ShowInDock:    false,
			LaunchAtLogin: false,
			ShowTraySpeed: true,
		},
		Updates: UpdateConfig{
			AutoCheck:          true,
			AutoDownload:       false,
			IncludePrereleases: false,
		},
	}
}

// Sanitize clamps and validates all config fields to safe defaults.
func (c *AppConfig) Sanitize() {
	if c.SchemaVersion < 1 {
		c.SchemaVersion = 1
	}
	switch c.Monitor.Mode {
	case ModeMinimal, ModeCompact, ModeFull:
	default:
		c.Monitor.Mode = ModeCompact
	}
	switch c.Monitor.Theme {
	case ThemeObsidian, ThemeWarm, ThemeCrystal, ThemeAlabaster, ThemeSystem:
	default:
		c.Monitor.Theme = ThemeObsidian
	}
	switch c.Monitor.DarkTheme {
	case ThemeObsidian, ThemeWarm:
	default:
		c.Monitor.DarkTheme = ThemeObsidian
	}
	switch c.Monitor.LightTheme {
	case ThemeCrystal, ThemeAlabaster:
	default:
		c.Monitor.LightTheme = ThemeCrystal
	}
	switch c.Monitor.AccentColor {
	case AccentDefault, AccentCobalt, AccentIris, AccentAmber, AccentMono, AccentPrism:
	default:
		c.Monitor.AccentColor = AccentDefault
	}
	if c.Monitor.Opacity < 0.45 || c.Monitor.Opacity > 1.0 {
		if c.Monitor.Opacity == 0 {
			c.Monitor.Opacity = 1.0
		} else if c.Monitor.Opacity < 0.45 {
			c.Monitor.Opacity = 0.45
		} else {
			c.Monitor.Opacity = 1.0
		}
	}
	if c.Monitor.Scale < 0.75 || c.Monitor.Scale > 1.5 {
		if c.Monitor.Scale == 0 {
			c.Monitor.Scale = 1.0
		} else if c.Monitor.Scale < 0.75 {
			c.Monitor.Scale = 0.75
		} else {
			c.Monitor.Scale = 1.5
		}
	}
	if strings.TrimSpace(c.Monitor.SelectedProxyGroup) == "" {
		c.Monitor.SelectedProxyGroup = "auto"
	}
	if strings.TrimSpace(c.Monitor.SelectedSubscription) == "" {
		c.Monitor.SelectedSubscription = "auto"
	}
	if c.Monitor.RefreshInterval < 500 {
		c.Monitor.RefreshInterval = 1000
	} else if c.Monitor.RefreshInterval > 10000 {
		c.Monitor.RefreshInterval = 10000
	}
	switch c.Monitor.ChartHistorySeconds {
	case 30, 60, 120:
	default:
		c.Monitor.ChartHistorySeconds = 60
	}

	if c.Monitor.SnapThreshold == 0 {
		c.Monitor.SnapThreshold = DefaultSnapThreshold
	} else if c.Monitor.SnapThreshold < 8 {
		c.Monitor.SnapThreshold = 8
	} else if c.Monitor.SnapThreshold > 48 {
		c.Monitor.SnapThreshold = 48
	}

	if c.Connection.Mode != "manual" && c.Connection.Mode != "auto" {
		c.Connection.Mode = "auto"
	}
	c.Connection.Endpoint = strings.TrimSpace(c.Connection.Endpoint)
	if c.Connection.Endpoint == "" {
		c.Connection.Endpoint = "http://127.0.0.1:9097"
	}

	switch c.General.Language {
	case "system", "zh-CN", "en":
	default:
		c.General.Language = "system"
	}
}

// ResolveDataDir returns the isolated Clash Prism application data directory.
// It never shares or overwrites any Clash Traffic data directory.
func ResolveDataDir(override string) (string, error) {
	if strings.TrimSpace(override) != "" {
		return filepath.Clean(override), nil
	}
	if env := strings.TrimSpace(os.Getenv("CLASH_PRISM_DATA_DIR")); env != "" {
		return filepath.Clean(env), nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", fmt.Errorf("resolve user dir: %w", err)
		}
		switch runtime.GOOS {
		case "darwin":
			base = filepath.Join(home, "Library", "Application Support")
		case "windows":
			base = filepath.Join(home, "AppData", "Roaming")
		default:
			base = filepath.Join(home, ".config")
		}
	}
	return filepath.Join(base, AppName), nil
}

// Store manages atomic persistence and debounced writes for AppConfig.
type Store struct {
	mu      sync.RWMutex
	dir     string
	path    string
	cfg     AppConfig
	timer   *time.Timer
	dirty   bool
}

func NewStore(dataDir string) (*Store, error) {
	dir, err := ResolveDataDir(dataDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir %s: %w", dir, err)
	}
	s := &Store{
		dir:  dir,
		path: filepath.Join(dir, ConfigFile),
		cfg:  DefaultConfig(),
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) DataDir() string {
	return s.dir
}

func (s *Store) ConfigPath() string {
	return s.path
}

func (s *Store) DatabasePath() string {
	return filepath.Join(s.dir, DatabaseFile)
}

func (s *Store) LogPath() string {
	return filepath.Join(s.dir, LogFile)
}

func (s *Store) load() error {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.cfg = DefaultConfig()
			return s.saveLocked()
		}
		return err
	}

	// Start from defaults so missing fields in older configs inherit safe defaults.
	cfg := DefaultConfig()
	if err := json.Unmarshal(raw, &cfg); err != nil {
		// Corrupt config recovery: preserve corrupt file for inspection and reset safely.
		backupPath := fmt.Sprintf("%s.corrupt.%d", s.path, time.Now().Unix())
		_ = os.WriteFile(backupPath, raw, 0o600)
		s.cfg = DefaultConfig()
		return s.saveLocked()
	}
	cfg.Sanitize()
	s.cfg = cfg
	return nil
}

func (s *Store) Get() AppConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := s.cfg
	if s.cfg.Monitor.Position != nil {
		pos := *s.cfg.Monitor.Position
		cp.Monitor.Position = &pos
	}
	if s.cfg.Monitor.Size != nil {
		sz := *s.cfg.Monitor.Size
		cp.Monitor.Size = &sz
	}
	return cp
}

// Update mutates the config and persists immediately.
func (s *Store) Update(fn func(*AppConfig)) (AppConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.cfg)
	s.cfg.Sanitize()
	if err := s.saveLocked(); err != nil {
		return s.cfg, err
	}
	return s.copyLocked(), nil
}

// UpdateDebounced mutates the config in memory and persists after delay.
// Ideal for high-frequency window move/resize events.
func (s *Store) UpdateDebounced(delay time.Duration, fn func(*AppConfig)) AppConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.cfg)
	s.cfg.Sanitize()
	s.dirty = true
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(delay, func() {
		_ = s.Flush()
	})
	return s.copyLocked()
}

func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty {
		return nil
	}
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.dirty = false
	return s.saveLocked()
}

func (s *Store) ResetDefaults() (AppConfig, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = DefaultConfig()
	if err := s.saveLocked(); err != nil {
		return s.cfg, err
	}
	return s.copyLocked(), nil
}

func (s *Store) copyLocked() AppConfig {
	cp := s.cfg
	if s.cfg.Monitor.Position != nil {
		pos := *s.cfg.Monitor.Position
		cp.Monitor.Position = &pos
	}
	if s.cfg.Monitor.Size != nil {
		sz := *s.cfg.Monitor.Size
		cp.Monitor.Size = &sz
	}
	return cp
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
