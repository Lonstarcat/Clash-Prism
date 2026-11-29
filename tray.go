package main

import (
	_ "embed"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/Lonstarcat/Clash-Prism/internal/collector"
	"github.com/Lonstarcat/Clash-Prism/internal/config"
	"github.com/egoist/mygo"
	mygoupdater "github.com/egoist/mygo/plugins/updater"
)

//go:embed resources/tray-icon.png
var trayIconPNG []byte

type trayStrings struct {
	showMonitor   string
	hideMonitor   string
	modeMinimal   string
	modeCompact   string
	modeFull      string
	lockPosition  string
	alwaysOnTop   string
	clickThrough  string
	snapToEdges   string
	resetPosition string
	openDashboard string
	settings      string
	checkUpdates  string
	quit          string
}

func systemLocaleCandidates() []string {
	var out []string
	out = append(out, mygo.App.PreferredLanguages()...)
	if loc := strings.TrimSpace(mygo.App.Locale()); loc != "" {
		out = append(out, loc)
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func primarySystemLocale() string {
	for _, cand := range systemLocaleCandidates() {
		if s := strings.TrimSpace(cand); s != "" {
			return s
		}
	}
	return ""
}

func resolveLangFromCandidates(pref string, candidates []string) string {
	if pref == "zh-CN" {
		return "zh-CN"
	}
	if pref == "en" {
		return "en"
	}
	for _, raw := range candidates {
		loc := strings.ToLower(strings.TrimSpace(raw))
		if loc == "" || loc == "c" || loc == "posix" || strings.HasPrefix(loc, "c.") || strings.HasPrefix(loc, "posix.") {
			continue
		}
		if strings.HasPrefix(loc, "zh") {
			return "zh-CN"
		}
		return "en"
	}
	return "en"
}

func resolveTrayLang(pref string) string {
	return resolveLangFromCandidates(pref, systemLocaleCandidates())
}

func getTrayStrings(lang string) trayStrings {
	if lang == "zh-CN" {
		return trayStrings{
			showMonitor:   "显示悬浮监控器",
			hideMonitor:   "隐藏悬浮监控器",
			modeMinimal:   "极简横条",
			modeCompact:   "紧凑监控",
			modeFull:      "完整监控",
			lockPosition:  "固定位置",
			alwaysOnTop:   "始终置顶",
			clickThrough:  "穿透模式",
			snapToEdges:   "边缘磁吸吸附",
			resetPosition: "恢复默认位置",
			openDashboard: "打开完整 Dashboard",
			settings:      "设置…",
			checkUpdates:  "检查更新…",
			quit:          "退出 Clash Prism",
		}
	}
	return trayStrings{
		showMonitor:   "Show Monitor",
		hideMonitor:   "Hide Monitor",
		modeMinimal:   "Minimal Bar",
		modeCompact:   "Compact Monitor",
		modeFull:      "Full Monitor",
		lockPosition:  "Lock Position",
		alwaysOnTop:   "Always on Top",
		clickThrough:  "Click-Through Mode",
		snapToEdges:   "Snap to Screen Edges",
		resetPosition: "Reset Monitor Position",
		openDashboard: "Open Dashboard",
		settings:      "Settings…",
		checkUpdates:  "Check for Updates…",
		quit:          "Quit Clash Prism",
	}
}

type TrayManager struct {
	tray *mygo.Tray
	wc   *WindowController
	cfg  *config.Store

	itemToggleMon    *mygo.MenuItem
	itemMinimal      *mygo.MenuItem
	itemCompact      *mygo.MenuItem
	itemFull         *mygo.MenuItem
	itemLock         *mygo.MenuItem
	itemPin          *mygo.MenuItem
	itemClickThrough *mygo.MenuItem
	itemSnapEdges    *mygo.MenuItem
	itemResetPos     *mygo.MenuItem
	itemDashboard    *mygo.MenuItem
	itemSettings     *mygo.MenuItem
	itemCheckUpdates *mygo.MenuItem
	itemQuit         *mygo.MenuItem
}

func NewTrayManager(wc *WindowController, cfgStore *config.Store) (*TrayManager, error) {
	tm := &TrayManager{
		wc:  wc,
		cfg: cfgStore,
	}

	c := cfgStore.Get()
	tr := getTrayStrings(resolveTrayLang(c.General.Language))

	tm.itemToggleMon = &mygo.MenuItem{
		ID:    "toggle-monitor",
		Label: toggleMonitorLabel(c.Monitor.Visible, tr),
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			if wc.IsMonitorVisible() {
				wc.HideMonitor()
			} else {
				wc.ShowMonitor(false)
			}
		},
	}

	tm.itemMinimal = &mygo.MenuItem{
		ID:      "mode-minimal",
		Label:   tr.modeMinimal,
		Type:    mygo.MenuItemRadio,
		Checked: c.Monitor.Mode == config.ModeMinimal,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			wc.SetMode(config.ModeMinimal)
			if !wc.IsMonitorVisible() {
				wc.ShowMonitor(false)
			}
		},
	}
	tm.itemCompact = &mygo.MenuItem{
		ID:      "mode-compact",
		Label:   tr.modeCompact,
		Type:    mygo.MenuItemRadio,
		Checked: c.Monitor.Mode == config.ModeCompact,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			wc.SetMode(config.ModeCompact)
			if !wc.IsMonitorVisible() {
				wc.ShowMonitor(false)
			}
		},
	}
	tm.itemFull = &mygo.MenuItem{
		ID:      "mode-full",
		Label:   tr.modeFull,
		Type:    mygo.MenuItemRadio,
		Checked: c.Monitor.Mode == config.ModeFull,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			wc.SetMode(config.ModeFull)
			if !wc.IsMonitorVisible() {
				wc.ShowMonitor(false)
			}
		},
	}

	tm.itemLock = &mygo.MenuItem{
		ID:      "lock-pos",
		Label:   tr.lockPosition,
		Type:    mygo.MenuItemCheckbox,
		Checked: c.Monitor.Locked,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			cur := cfgStore.Get().Monitor.Locked
			wc.SetLocked(!cur)
		},
	}

	tm.itemPin = &mygo.MenuItem{
		ID:      "always-on-top",
		Label:   tr.alwaysOnTop,
		Type:    mygo.MenuItemCheckbox,
		Checked: c.Monitor.AlwaysOnTop,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			cur := cfgStore.Get().Monitor.AlwaysOnTop
			wc.SetAlwaysOnTop(!cur)
		},
	}

	tm.itemClickThrough = &mygo.MenuItem{
		ID:      "click-through",
		Label:   tr.clickThrough,
		Type:    mygo.MenuItemCheckbox,
		Checked: c.Monitor.ClickThrough,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			wc.ToggleClickThrough()
		},
	}

	tm.itemSnapEdges = &mygo.MenuItem{
		ID:      "snap-edges",
		Label:   tr.snapToEdges,
		Type:    mygo.MenuItemCheckbox,
		Checked: c.Monitor.SnapToEdges,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			cur := cfgStore.Get().Monitor
			wc.SetSnapToEdges(!cur.SnapToEdges, cur.SnapThreshold)
		},
	}

	tm.itemResetPos = &mygo.MenuItem{
		ID:    "reset-pos",
		Label: tr.resetPosition,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			wc.ResetMonitorPosition()
		},
	}

	tm.itemDashboard = &mygo.MenuItem{
		ID:    "open-dashboard",
		Label: tr.openDashboard,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			wc.OpenDashboard()
		},
	}

	tm.itemSettings = &mygo.MenuItem{
		ID:    "open-settings",
		Label: tr.settings,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			wc.OpenSettings()
		},
	}

	tm.itemCheckUpdates = &mygo.MenuItem{
		ID:    "check-updates",
		Label: tr.checkUpdates,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			mygoupdater.CheckForUpdates()
		},
	}

	tm.itemQuit = &mygo.MenuItem{
		ID:    "quit",
		Label: tr.quit,
		Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
			mygo.App.Quit()
		},
	}

	menu := mygo.NewMenu([]*mygo.MenuItem{
		tm.itemToggleMon,
		mygo.Separator(),
		tm.itemMinimal,
		tm.itemCompact,
		tm.itemFull,
		mygo.Separator(),
		tm.itemLock,
		tm.itemPin,
		tm.itemClickThrough,
		tm.itemSnapEdges,
		tm.itemResetPos,
		mygo.Separator(),
		tm.itemDashboard,
		tm.itemSettings,
		tm.itemCheckUpdates,
		mygo.Separator(),
		tm.itemQuit,
	})

	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:              "clash-prism-tray",
		Icon:            trayIconPNG,
		IconIsTemplate:  false,
		MonospacedTitle: true,
		ToolTip:         "Clash Prism",
		Menu:            menu,
	})
	if err != nil {
		return nil, err
	}
	tm.tray = tray
	return tm, nil
}

func toggleMonitorLabel(visible bool, tr trayStrings) string {
	if visible {
		return tr.hideMonitor
	}
	return tr.showMonitor
}

func (tm *TrayManager) SyncConfig(c config.AppConfig) {
	if tm == nil || tm.tray == nil {
		return
	}
	tr := getTrayStrings(resolveTrayLang(c.General.Language))
	tm.itemToggleMon.SetLabel(toggleMonitorLabel(c.Monitor.Visible, tr))
	tm.itemMinimal.SetLabel(tr.modeMinimal)
	tm.itemCompact.SetLabel(tr.modeCompact)
	tm.itemFull.SetLabel(tr.modeFull)
	tm.itemLock.SetLabel(tr.lockPosition)
	tm.itemPin.SetLabel(tr.alwaysOnTop)
	tm.itemClickThrough.SetLabel(tr.clickThrough)
	tm.itemSnapEdges.SetLabel(tr.snapToEdges)
	tm.itemResetPos.SetLabel(tr.resetPosition)
	tm.itemDashboard.SetLabel(tr.openDashboard)
	tm.itemSettings.SetLabel(tr.settings)
	tm.itemCheckUpdates.SetLabel(tr.checkUpdates)
	tm.itemQuit.SetLabel(tr.quit)

	tm.itemMinimal.SetChecked(c.Monitor.Mode == config.ModeMinimal)
	tm.itemCompact.SetChecked(c.Monitor.Mode == config.ModeCompact)
	tm.itemFull.SetChecked(c.Monitor.Mode == config.ModeFull)
	tm.itemLock.SetChecked(c.Monitor.Locked)
	tm.itemPin.SetChecked(c.Monitor.AlwaysOnTop)
	tm.itemClickThrough.SetChecked(c.Monitor.ClickThrough)
	tm.itemSnapEdges.SetChecked(c.Monitor.SnapToEdges)
	if !c.General.ShowTraySpeed && runtime.GOOS == "darwin" {
		tm.tray.SetTitle("")
	}
}

func (tm *TrayManager) UpdateSpeed(snap collector.MonitorSnapshot) {
	if tm == nil || tm.tray == nil || runtime.GOOS != "darwin" {
		return
	}
	if !tm.cfg.Get().General.ShowTraySpeed {
		return
	}
	if snap.Status != collector.StatusRunning {
		tm.tray.SetTitle("")
		return
	}
	tm.tray.SetTitle(" " + formatCompactRate(snap.DownSpeed))
}

func (tm *TrayManager) Destroy() {
	if tm != nil && tm.tray != nil {
		tm.tray.Destroy()
	}
}

func formatCompactRate(bps int64) string {
	if bps < 1024 {
		return fmt.Sprintf("%dB/s", bps)
	}
	kb := float64(bps) / 1024
	if kb < 1024 {
		if kb >= 100 {
			return fmt.Sprintf("%.0fK", kb)
		}
		return fmt.Sprintf("%.1fK", kb)
	}
	mb := kb / 1024
	if mb < 1024 {
		return fmt.Sprintf("%.1fM", mb)
	}
	return fmt.Sprintf("%.2fG", mb/1024)
}
