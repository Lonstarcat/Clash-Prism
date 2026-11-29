package main

import (
	"github.com/Lonstarcat/Clash-Prism/internal/config"
	"github.com/egoist/mygo"
	mygoupdater "github.com/egoist/mygo/plugins/updater"
)

// UpdateStatus describes the active Ed25519-signed GitHub Releases auto-update state.
type UpdateStatus struct {
	Enabled            bool   `json:"enabled"`
	CurrentVersion     string `json:"currentVersion"`
	AvailableVersion   string `json:"availableVersion"`
	LastCheckUnix      int64  `json:"lastCheckUnix"`
	Repo               string `json:"repo"`
	AutoCheck          bool   `json:"autoCheck"`
	AutoDownload       bool   `json:"autoDownload"`
	IncludePrereleases bool   `json:"includePrereleases"`
}

// UpdateManager coordinates MyGo's native Ed25519-signed updater with Clash Prism preferences.
type UpdateManager struct {
	cfgStore *config.Store
	wc       *WindowController
}

func NewUpdateManager(cfgStore *config.Store, wc *WindowController) *UpdateManager {
	return &UpdateManager{
		cfgStore: cfgStore,
		wc:       wc,
	}
}

func (m *UpdateManager) ApplyConfig(u config.UpdateConfig) {
	mygo.Updater.SetPrereleases(u.IncludePrereleases)
	mygoupdater.SetAutomaticChecks(u.AutoCheck)
	mygoupdater.SetAutomaticDownloads(u.AutoDownload)
}

func (m *UpdateManager) Status() UpdateStatus {
	u := m.cfgStore.Get().Updates
	var lastCheck int64
	if t := mygoupdater.LastCheck(); !t.IsZero() {
		lastCheck = t.Unix()
	}
	return UpdateStatus{
		Enabled:            mygo.Updater.Enabled(),
		CurrentVersion:     config.AppVersion,
		AvailableVersion:   mygoupdater.AvailableVersion(),
		LastCheckUnix:      lastCheck,
		Repo:               config.UpdateRepo,
		AutoCheck:          u.AutoCheck,
		AutoDownload:       u.AutoDownload,
		IncludePrereleases: u.IncludePrereleases,
	}
}

// UpdateService exposes independent signed auto-update controls to the Preact frontend.
type UpdateService struct {
	cfgStore *config.Store
	wc       *WindowController
	mgr      *UpdateManager
}

func (s *UpdateService) GetStatus() UpdateStatus {
	return s.mgr.Status()
}

func (s *UpdateService) CheckForUpdates() {
	mygoupdater.CheckForUpdates()
}

func (s *UpdateService) UpdateSettings(patch config.UpdateConfig) config.AppConfig {
	updated, _ := s.cfgStore.Update(func(c *config.AppConfig) {
		c.Updates = patch
	})
	s.mgr.ApplyConfig(updated.Updates)
	s.wc.notifySync(updated)
	return updated
}
