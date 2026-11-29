package main

import (
	"context"
	"runtime"
	"time"

	"github.com/Lonstarcat/Clash-Prism/internal/collector"
	"github.com/Lonstarcat/Clash-Prism/internal/config"
	"github.com/Lonstarcat/Clash-Prism/internal/store"
	"github.com/egoist/mygo"
)

type SystemInfo struct {
	AppName              string `json:"appName"`
	Version              string `json:"version"`
	Platform             string `json:"platform"`
	Arch                 string `json:"arch"`
	DataDir              string `json:"dataDir"`
	IsSystemDark         bool   `json:"isSystemDark"`
	SystemLocale         string `json:"systemLocale"`
	SettingsVisible      bool   `json:"settingsVisible"`
	ClickThroughShortcut string `json:"clickThroughShortcut"`
	AutoUpdateNote       string `json:"autoUpdateNote"`
	License              string `json:"license"`
}

type ConnectionTestResult struct {
	OK      bool   `json:"ok"`
	Version string `json:"version,omitempty"`
	Error   string `json:"error,omitempty"`
}

// MonitorService exposes floating monitor state, window controls, and preferences to Preact.
type MonitorService struct {
	cfgStore  *config.Store
	collector *collector.Collector
	wc        *WindowController
	updateMgr *UpdateManager
}

func (s *MonitorService) GetSnapshot() collector.MonitorSnapshot {
	return s.collector.Snapshot()
}

func (s *MonitorService) GetConfig() config.AppConfig {
	return s.cfgStore.Get()
}

func (s *MonitorService) GetSystemInfo() SystemInfo {
	return SystemInfo{
		AppName:              config.AppName,
		Version:              config.AppVersion,
		Platform:             runtime.GOOS,
		Arch:                 runtime.GOARCH,
		DataDir:              s.cfgStore.DataDir(),
		IsSystemDark:         mygo.Theme.IsDark(),
		SystemLocale:         primarySystemLocale(),
		SettingsVisible:      s.wc.IsSettingsVisible(),
		ClickThroughShortcut: config.DefaultClickThroughShortcut,
		AutoUpdateNote:       "Ed25519 signed independent channel (" + config.UpdateRepo + ")",
		License:              "MIT",
	}
}

func (s *MonitorService) SetMode(mode string) config.AppConfig {
	return s.wc.SetMode(config.MonitorMode(mode))
}

func (s *MonitorService) SetLocked(locked bool) config.AppConfig {
	return s.wc.SetLocked(locked)
}

func (s *MonitorService) SetAlwaysOnTop(top bool) config.AppConfig {
	return s.wc.SetAlwaysOnTop(top)
}

func (s *MonitorService) SetClickThrough(enabled bool) config.AppConfig {
	return s.wc.SetClickThrough(enabled)
}

func (s *MonitorService) SetSnapToEdges(enabled bool, threshold int) config.AppConfig {
	return s.wc.SetSnapToEdges(enabled, threshold)
}

func (s *MonitorService) SetTheme(theme string) config.AppConfig {
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Theme = config.ThemeName(theme)
	})
	s.wc.notifySync(updated)
	return updated
}

func (s *MonitorService) SetSystemThemePair(darkTheme, lightTheme string) config.AppConfig {
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.DarkTheme = config.ThemeName(darkTheme)
		c.Monitor.LightTheme = config.ThemeName(lightTheme)
	})
	s.wc.notifySync(updated)
	return updated
}

func (s *MonitorService) SetAccentColor(accent string) config.AppConfig {
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.AccentColor = config.AccentName(accent)
	})
	s.wc.notifySync(updated)
	return updated
}

func (s *MonitorService) SetOpacity(opacity float64) config.AppConfig {
	return s.wc.SetOpacity(opacity)
}

func (s *MonitorService) SetScale(scale float64) config.AppConfig {
	return s.wc.SetScale(scale)
}

func (s *MonitorService) SetProxyGroup(group string) config.AppConfig {
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.SelectedProxyGroup = group
	})
	s.collector.RefreshDerived()
	s.wc.notifySync(updated)
	return updated
}

func (s *MonitorService) SetSubscription(sub string) config.AppConfig {
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.SelectedSubscription = sub
	})
	s.collector.RefreshDerived()
	s.wc.notifySync(updated)
	return updated
}

func (s *MonitorService) UpdateMonitorSettings(patch config.MonitorConfig) config.AppConfig {
	prev := s.cfgStore.Get()
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Mode = patch.Mode
		c.Monitor.Locked = patch.Locked
		c.Monitor.AlwaysOnTop = patch.AlwaysOnTop
		c.Monitor.SnapToEdges = patch.SnapToEdges
		c.Monitor.SnapThreshold = patch.SnapThreshold
		c.Monitor.ClickThrough = patch.ClickThrough
		c.Monitor.Theme = patch.Theme
		c.Monitor.DarkTheme = patch.DarkTheme
		c.Monitor.LightTheme = patch.LightTheme
		c.Monitor.AccentColor = patch.AccentColor
		c.Monitor.Opacity = patch.Opacity
		c.Monitor.Scale = patch.Scale
		c.Monitor.SelectedProxyGroup = patch.SelectedProxyGroup
		c.Monitor.SelectedSubscription = patch.SelectedSubscription
		c.Monitor.RefreshInterval = patch.RefreshInterval
		c.Monitor.ChartHistorySeconds = patch.ChartHistorySeconds
		c.Monitor.Fields = patch.Fields
	})

	if prev.Monitor.Locked != updated.Monitor.Locked {
		s.wc.SetLocked(updated.Monitor.Locked)
	}
	if prev.Monitor.AlwaysOnTop != updated.Monitor.AlwaysOnTop {
		s.wc.SetAlwaysOnTop(updated.Monitor.AlwaysOnTop)
	}
	if prev.Monitor.ClickThrough != updated.Monitor.ClickThrough {
		s.wc.SetClickThrough(updated.Monitor.ClickThrough)
	}
	if prev.Monitor.SnapToEdges != updated.Monitor.SnapToEdges || prev.Monitor.SnapThreshold != updated.Monitor.SnapThreshold {
		s.wc.SetSnapToEdges(updated.Monitor.SnapToEdges, updated.Monitor.SnapThreshold)
	}
	if prev.Monitor.Opacity != updated.Monitor.Opacity {
		s.wc.SetOpacity(updated.Monitor.Opacity)
	}
	if prev.Monitor.Mode != updated.Monitor.Mode || prev.Monitor.Scale != updated.Monitor.Scale {
		s.wc.applyMonitorGeometry(prev.Monitor.Mode, updated)
	}
	s.collector.RefreshDerived()
	s.wc.notifySync(updated)
	return updated
}

func (s *MonitorService) UpdateGeneralSettings(general config.GeneralConfig) config.AppConfig {
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.General = general
	})
	if runtime.GOOS == "darwin" {
		if updated.General.ShowInDock {
			mygo.App.SetActivationPolicy(mygo.ActivationPolicyRegular)
		} else {
			mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
		}
	}
	_ = mygo.App.SetOpenAtLogin(updated.General.LaunchAtLogin)
	s.wc.notifySync(updated)
	return updated
}

func (s *MonitorService) ResetMonitorPosition() config.AppConfig {
	return s.wc.ResetMonitorPosition()
}

func (s *MonitorService) ResetDefaults() config.AppConfig {
	updated, _ := s.cfgStore.ResetDefaults()
	s.wc.SetLocked(updated.Monitor.Locked)
	s.wc.SetAlwaysOnTop(updated.Monitor.AlwaysOnTop)
	s.wc.SetClickThrough(updated.Monitor.ClickThrough)
	s.wc.SetOpacity(updated.Monitor.Opacity)
	s.wc.ResetMonitorPosition()
	if s.updateMgr != nil {
		s.updateMgr.ApplyConfig(updated.Updates)
	}
	s.collector.RefreshDerived()
	s.wc.notifySync(updated)
	return updated
}

func (s *MonitorService) ShowMonitor() {
	s.wc.ShowMonitor(false)
}

func (s *MonitorService) HideMonitor() {
	s.wc.HideMonitor()
}

func (s *MonitorService) OpenDashboard() {
	s.wc.OpenDashboard()
}

func (s *MonitorService) OpenSettings() {
	s.wc.OpenSettings()
}

func (s *MonitorService) OpenSettingsTab(tab string) {
	s.wc.OpenSettingsTab(tab)
}

func (s *MonitorService) CloseCurrentWindow(ctx context.Context) {
	if win := mygo.CallerWindow(ctx); win != nil {
		win.Hide()
	}
}

// ConnectionService manages Mihomo / Clash Verge Rev endpoint configuration.
type ConnectionService struct {
	cfgStore  *config.Store
	collector *collector.Collector
	wc        *WindowController
}

func (s *ConnectionService) UpdateConnection(conn config.ConnectionConfig) config.AppConfig {
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.Connection = conn
	})
	s.collector.TriggerReconnect()
	s.wc.notifySync(updated)
	return updated
}

func (s *ConnectionService) TestConnection(endpoint, secret string) ConnectionTestResult {
	ver, err := s.collector.TestEndpoint(endpoint, secret)
	if err != nil {
		return ConnectionTestResult{OK: false, Error: err.Error()}
	}
	return ConnectionTestResult{OK: true, Version: ver}
}

func (s *ConnectionService) Reconnect() {
	s.collector.TriggerReconnect()
}

// DashboardService powers the full Clash Prism traffic analytics dashboard.
type DashboardService struct {
	dbStore   *store.Store
	collector *collector.Collector
}

func (s *DashboardService) GetOverview(timeRange string, proxyOnly bool) (store.OverviewStats, error) {
	return s.dbStore.QueryOverview(store.TimeRange(timeRange), proxyOnly, time.Now())
}

func (s *DashboardService) GetBreakdown(dimension, timeRange string, proxyOnly bool, search string) ([]store.TrafficRankRow, error) {
	return s.dbStore.QueryBreakdown(dimension, store.TimeRange(timeRange), proxyOnly, search, 120, time.Now())
}

func (s *DashboardService) GetLiveConnections() []collector.LiveConnectionRow {
	return s.collector.LiveConnections()
}

func (s *DashboardService) GetAccessLog(search string, proxyOnly bool, limit int) ([]store.AccessLogRow, error) {
	return s.dbStore.QueryAccessLog(search, proxyOnly, limit)
}

func (s *DashboardService) ExportCSV(timeRange string, proxyOnly bool) (string, error) {
	return s.dbStore.ExportCSV(store.TimeRange(timeRange), proxyOnly, time.Now())
}

func (s *DashboardService) ClearHistory() error {
	return s.dbStore.ClearHistory()
}
