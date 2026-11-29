package main

import (
	"github.com/Lonstarcat/Clash-Prism/internal/collector"
	"github.com/Lonstarcat/Clash-Prism/internal/config"
	"github.com/egoist/mygo"
)

type SystemThemePayload struct {
	IsDark bool `json:"isDark"`
}

type WindowVisibilityPayload struct {
	View    string `json:"view"`
	Visible bool   `json:"visible"`
}

type SettingsTabPayload struct {
	Tab string `json:"tab"`
}

var (
	MonitorTickEvent      = mygo.NewEvent[collector.MonitorSnapshot]("monitor:tick")
	ConfigChangedEvent    = mygo.NewEvent[config.AppConfig]("config:changed")
	SystemThemeEvent      = mygo.NewEvent[SystemThemePayload]("theme:system")
	WindowVisibilityEvent = mygo.NewEvent[WindowVisibilityPayload]("window:visibility")
	SettingsTabEvent      = mygo.NewEvent[SettingsTabPayload]("settings:tab")
)
