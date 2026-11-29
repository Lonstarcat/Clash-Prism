package main

import (
	"github.com/clash-prism/clash-prism/internal/collector"
	"github.com/clash-prism/clash-prism/internal/config"
	"github.com/egoist/mygo"
)

type SystemThemePayload struct {
	IsDark bool `json:"isDark"`
}

type WindowVisibilityPayload struct {
	View    string `json:"view"`
	Visible bool   `json:"visible"`
}

var (
	MonitorTickEvent      = mygo.NewEvent[collector.MonitorSnapshot]("monitor:tick")
	ConfigChangedEvent    = mygo.NewEvent[config.AppConfig]("config:changed")
	SystemThemeEvent      = mygo.NewEvent[SystemThemePayload]("theme:system")
	WindowVisibilityEvent = mygo.NewEvent[WindowVisibilityPayload]("window:visibility")
)
