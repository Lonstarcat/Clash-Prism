package main

import (
	"log"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Lonstarcat/Clash-Prism/internal/collector"
	"github.com/Lonstarcat/Clash-Prism/internal/config"
	"github.com/Lonstarcat/Clash-Prism/internal/winmgr"
	"github.com/egoist/mygo"
)

// WindowController is the single owner of Monitor, Dashboard, and Settings windows.
// It guarantees no duplicate windows are created and isolates native desktop API calls.
type WindowController struct {
	cfgStore  *config.Store
	collector *collector.Collector

	mu               sync.Mutex
	monitorWin       *mygo.Window
	dashboardWin     *mygo.Window
	settingsWin      *mygo.Window
	snapTimer        *time.Timer
	programmaticMove atomic.Bool
	monitorVisible   atomic.Bool
	dashboardVisible atomic.Bool
	settingsVisible  atomic.Bool
	quitting         atomic.Bool

	onStateSync func(cfg config.AppConfig)
	cleanups    []func()
}

func NewWindowController(cfgStore *config.Store, col *collector.Collector) *WindowController {
	return &WindowController{
		cfgStore:  cfgStore,
		collector: col,
	}
}

func (wc *WindowController) SetOnStateSync(fn func(cfg config.AppConfig)) {
	wc.mu.Lock()
	defer wc.mu.Unlock()
	wc.onStateSync = fn
}

func (wc *WindowController) InitSystemListeners() {
	offDisplays := mygo.Screen.OnDisplaysChanged(func() {
		wc.ReclampMonitorWindow()
	})
	offTheme := mygo.Theme.OnUpdated(func() {
		_ = SystemThemeEvent.Broadcast(SystemThemePayload{IsDark: mygo.Theme.IsDark()})
	})
	offLocale := mygo.App.OnLocaleChanged(func(_ string) {
		wc.notifySync(wc.cfgStore.Get())
	})
	var offShortcut func()
	if err := mygo.GlobalShortcut.Register(config.DefaultClickThroughShortcut, func() {
		wc.ToggleClickThrough()
	}); err != nil {
		log.Printf("global shortcut (%s) registration skipped: %v", config.DefaultClickThroughShortcut, err)
	} else {
		offShortcut = func() {
			mygo.GlobalShortcut.Unregister(config.DefaultClickThroughShortcut)
		}
	}
	wc.mu.Lock()
	wc.cleanups = append(wc.cleanups, offDisplays, offTheme, offLocale, offShortcut)
	wc.mu.Unlock()
}

func (wc *WindowController) cancelSnapTimerLocked() {
	if wc.snapTimer != nil {
		wc.snapTimer.Stop()
		wc.snapTimer = nil
	}
}

func (wc *WindowController) Cleanup() {
	wc.quitting.Store(true)
	wc.mu.Lock()
	wc.cancelSnapTimerLocked()
	cleanups := wc.cleanups
	wc.cleanups = nil
	wc.mu.Unlock()
	for _, fn := range cleanups {
		if fn != nil {
			fn()
		}
	}
}

func (wc *WindowController) IsMonitorVisible() bool {
	return wc.monitorVisible.Load()
}

func (wc *WindowController) IsDashboardVisible() bool {
	return wc.dashboardVisible.Load()
}

func (wc *WindowController) IsSettingsVisible() bool {
	return wc.settingsVisible.Load()
}

func (wc *WindowController) broadcastSettingsVisibility(visible bool) {
	_ = WindowVisibilityEvent.Broadcast(WindowVisibilityPayload{View: "settings", Visible: visible})
}

func localizedDashboardTitle(langPref string) string {
	if resolveTrayLang(langPref) == "zh-CN" {
		return "Clash Prism — 流量分析面板"
	}
	return "Clash Prism — Traffic Dashboard"
}

func localizedSettingsTitle(langPref string) string {
	if resolveTrayLang(langPref) == "zh-CN" {
		return "Clash Prism — 设置"
	}
	return "Clash Prism — Settings"
}

func (wc *WindowController) BroadcastSnapshot(snap collector.MonitorSnapshot) {
	wc.mu.Lock()
	mon := wc.monitorWin
	dash := wc.dashboardWin
	set := wc.settingsWin
	wc.mu.Unlock()

	// Pause rendering updates for hidden windows to minimize idle CPU/GPU usage.
	if mon != nil && wc.monitorVisible.Load() {
		_ = MonitorTickEvent.Emit(mon, snap)
	}
	if dash != nil && wc.dashboardVisible.Load() {
		_ = MonitorTickEvent.Emit(dash, snap)
	}
	if set != nil && wc.settingsVisible.Load() {
		_ = MonitorTickEvent.Emit(set, snap)
	}
}

func (wc *WindowController) currentDisplays() []winmgr.DisplayInfo {
	raw := mygo.Screen.Displays()
	out := make([]winmgr.DisplayInfo, 0, len(raw))
	for _, d := range raw {
		out = append(out, winmgr.DisplayInfo{
			ID: d.ID,
			WorkArea: winmgr.Rect{
				X:      d.WorkArea.X,
				Y:      d.WorkArea.Y,
				Width:  d.WorkArea.Width,
				Height: d.WorkArea.Height,
			},
			Bounds: winmgr.Rect{
				X:      d.Bounds.X,
				Y:      d.Bounds.Y,
				Width:  d.Bounds.Width,
				Height: d.Bounds.Height,
			},
			ScaleFactor: d.ScaleFactor,
			Primary:     d.Primary,
		})
	}
	return out
}

func (wc *WindowController) ensureMonitorWindowLocked() *mygo.Window {
	if wc.monitorWin != nil && !wc.monitorWin.IsDestroyed() {
		return wc.monitorWin
	}

	cfg := wc.cfgStore.Get()
	w, h := winmgr.ScaledDimensions(cfg.Monitor.Mode, cfg.Monitor.Scale)
	displays := wc.currentDisplays()

	var x, y int
	var dispID int64
	if cfg.Monitor.Position != nil {
		x, y, dispID = winmgr.ClampToDisplays(cfg.Monitor.Position.X, cfg.Monitor.Position.Y, w, h, cfg.Monitor.DisplayID, displays)
	} else {
		primary := mygo.Screen.PrimaryDisplay()
		wa := winmgr.Rect{
			X:      primary.WorkArea.X,
			Y:      primary.WorkArea.Y,
			Width:  primary.WorkArea.Width,
			Height: primary.WorkArea.Height,
		}
		x, y = winmgr.DefaultTopRightPosition(wa, w, h)
		dispID = primary.ID
	}

	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "Clash Prism",
		URL:             "/?view=monitor",
		Width:           w,
		Height:          h,
		X:               x,
		Y:               y,
		UseContentSize:  true,
		Hidden:          true,
		Frameless:       true,
		Transparent:     true,
		CornerRadius:    12,
		AlwaysOnTop:     cfg.Monitor.AlwaysOnTop,
		DisableMove:     cfg.Monitor.Locked,
		DisableResize:   true,
		DisableMinimize: true,
		DisableMaximize: true,
		DisableFullScreen: true,
		SkipTaskbar:       true,
		IgnoreMouseEvents: cfg.Monitor.ClickThrough,
		Opacity:           cfg.Monitor.Opacity,
	})

	if cfg.Monitor.ClickThrough {
		win.SetIgnoreMouseEvents(true)
	}

	if runtime.GOOS == "darwin" {
		// Allow floating across macOS Spaces when AlwaysOnTop is enabled
		win.SetVisibleOnAllWorkspaces(cfg.Monitor.AlwaysOnTop)
	}

	win.OnReadyToShow(func() {
		if wc.cfgStore.Get().Monitor.Visible {
			win.ShowInactive()
			wc.monitorVisible.Store(true)
			_ = WindowVisibilityEvent.Emit(win, WindowVisibilityPayload{View: "monitor", Visible: true})
		}
	})

	win.OnShow(func() {
		wc.monitorVisible.Store(true)
		_ = WindowVisibilityEvent.Emit(win, WindowVisibilityPayload{View: "monitor", Visible: true})
		_ = MonitorTickEvent.Emit(win, wc.collector.Snapshot())
	})

	win.OnHide(func() {
		wc.monitorVisible.Store(false)
		_ = WindowVisibilityEvent.Emit(win, WindowVisibilityPayload{View: "monitor", Visible: false})
	})

	win.OnClose(func(e *mygo.CloseEvent) {
		if wc.quitting.Load() {
			return
		}
		e.PreventDefault()
		win.Hide()
		wc.monitorVisible.Store(false)
		updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
			c.Monitor.Visible = false
		})
		wc.notifySync(updated)
	})

	win.OnMove(func() {
		if wc.programmaticMove.Load() {
			return
		}
		// If locked, enforce position immutability even if OS attempted a drag.
		curCfg := wc.cfgStore.Get()
		if curCfg.Monitor.Locked && curCfg.Monitor.Position != nil {
			wc.programmaticMove.Store(true)
			win.SetPosition(curCfg.Monitor.Position.X, curCfg.Monitor.Position.Y)
			time.AfterFunc(80*time.Millisecond, func() {
				wc.programmaticMove.Store(false)
			})
			return
		}
		px, py := win.Position()
		bounds := win.Bounds()
		disp := mygo.Screen.DisplayMatching(bounds)
		wc.cfgStore.UpdateDebounced(400*time.Millisecond, func(c *config.AppConfig) {
			c.Monitor.Position = &config.WindowPos{X: px, Y: py}
			c.Monitor.DisplayID = disp.ID
		})
		if curCfg.Monitor.SnapToEdges {
			wc.scheduleEdgeSnap(win)
		}
	})

	// Save initial computed position if none existed
	if cfg.Monitor.Position == nil {
		wc.cfgStore.UpdateDebounced(200*time.Millisecond, func(c *config.AppConfig) {
			c.Monitor.Position = &config.WindowPos{X: x, Y: y}
			c.Monitor.DisplayID = dispID
		})
	}

	wc.monitorWin = win
	return win
}

func (wc *WindowController) ShowMonitor(activate bool) {
	wc.mu.Lock()
	win := wc.ensureMonitorWindowLocked()
	wc.mu.Unlock()

	if activate && !wc.cfgStore.Get().Monitor.ClickThrough {
		win.Show()
	} else {
		win.ShowInactive()
	}
	wc.monitorVisible.Store(true)
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Visible = true
	})
	_ = WindowVisibilityEvent.Emit(win, WindowVisibilityPayload{View: "monitor", Visible: true})
	_ = MonitorTickEvent.Emit(win, wc.collector.Snapshot())
	wc.notifySync(updated)
}

func (wc *WindowController) HideMonitor() {
	wc.mu.Lock()
	wc.cancelSnapTimerLocked()
	win := wc.monitorWin
	wc.mu.Unlock()

	if win != nil && !win.IsDestroyed() {
		win.Hide()
	}
	wc.monitorVisible.Store(false)
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Visible = false
	})
	wc.notifySync(updated)
}

func (wc *WindowController) SetLocked(locked bool) config.AppConfig {
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Locked = locked
	})

	wc.mu.Lock()
	if locked {
		wc.cancelSnapTimerLocked()
	}
	win := wc.monitorWin
	wc.mu.Unlock()

	if win != nil && !win.IsDestroyed() {
		// Record exact position before locking so position stays rock-solid.
		if locked {
			px, py := win.Position()
			updated, _ = wc.cfgStore.Update(func(c *config.AppConfig) {
				c.Monitor.Position = &config.WindowPos{X: px, Y: py}
			})
		}
		win.SetMovable(!locked)
		win.SetResizable(false)
	}

	wc.notifySync(updated)
	return updated
}

func (wc *WindowController) SetAlwaysOnTop(top bool) config.AppConfig {
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.AlwaysOnTop = top
	})

	wc.mu.Lock()
	win := wc.monitorWin
	wc.mu.Unlock()

	if win != nil && !win.IsDestroyed() {
		win.SetAlwaysOnTop(top)
		if runtime.GOOS == "darwin" {
			win.SetVisibleOnAllWorkspaces(top)
		}
	}

	wc.notifySync(updated)
	return updated
}

func (wc *WindowController) SetClickThrough(enabled bool) config.AppConfig {
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.ClickThrough = enabled
	})

	wc.mu.Lock()
	win := wc.monitorWin
	wc.mu.Unlock()

	if win != nil && !win.IsDestroyed() {
		win.SetIgnoreMouseEvents(enabled)
	}

	wc.notifySync(updated)
	return updated
}

func (wc *WindowController) ToggleClickThrough() config.AppConfig {
	cur := wc.cfgStore.Get().Monitor.ClickThrough
	return wc.SetClickThrough(!cur)
}

func (wc *WindowController) SetSnapToEdges(enabled bool, threshold int) config.AppConfig {
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.SnapToEdges = enabled
		if threshold > 0 {
			c.Monitor.SnapThreshold = threshold
		}
	})

	wc.mu.Lock()
	if !enabled {
		wc.cancelSnapTimerLocked()
	}
	win := wc.monitorWin
	wc.mu.Unlock()

	if enabled && !updated.Monitor.Locked && win != nil && !win.IsDestroyed() && wc.monitorVisible.Load() {
		wc.performEdgeSnap(win)
	}

	wc.notifySync(updated)
	return updated
}

func (wc *WindowController) scheduleEdgeSnap(win *mygo.Window) {
	wc.mu.Lock()
	wc.cancelSnapTimerLocked()
	wc.snapTimer = time.AfterFunc(160*time.Millisecond, func() {
		wc.performEdgeSnap(win)
	})
	wc.mu.Unlock()
}

func (wc *WindowController) performEdgeSnap(win *mygo.Window) {
	if wc.quitting.Load() || wc.programmaticMove.Load() || win == nil || win.IsDestroyed() {
		return
	}
	cfg := wc.cfgStore.Get()
	if cfg.Monitor.Locked || !cfg.Monitor.SnapToEdges {
		return
	}

	px, py := win.Position()
	w, h := win.Size()
	if w <= 0 || h <= 0 {
		w, h = winmgr.ScaledDimensions(cfg.Monitor.Mode, cfg.Monitor.Scale)
	}
	displays := wc.currentDisplays()
	sx, sy, dispID, snapped := winmgr.SnapToDisplays(px, py, w, h, displays, cfg.Monitor.SnapThreshold)
	if !snapped {
		return
	}

	wc.programmaticMove.Store(true)
	win.SetPosition(sx, sy)
	time.AfterFunc(120*time.Millisecond, func() {
		wc.programmaticMove.Store(false)
	})

	wc.cfgStore.UpdateDebounced(200*time.Millisecond, func(c *config.AppConfig) {
		c.Monitor.Position = &config.WindowPos{X: sx, Y: sy}
		c.Monitor.DisplayID = dispID
	})
}

func (wc *WindowController) SetMode(mode config.MonitorMode) config.AppConfig {
	prev := wc.cfgStore.Get()
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Mode = mode
	})

	wc.applyMonitorGeometry(prev.Monitor.Mode, updated)
	wc.notifySync(updated)
	return updated
}

func (wc *WindowController) SetOpacity(opacity float64) config.AppConfig {
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Opacity = opacity
	})
	wc.mu.Lock()
	win := wc.monitorWin
	wc.mu.Unlock()
	if win != nil && !win.IsDestroyed() {
		win.SetOpacity(updated.Monitor.Opacity)
	}
	wc.notifySync(updated)
	return updated
}

func (wc *WindowController) SetScale(scale float64) config.AppConfig {
	prev := wc.cfgStore.Get()
	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Scale = scale
	})
	wc.applyMonitorGeometry(prev.Monitor.Mode, updated)
	wc.notifySync(updated)
	return updated
}

func (wc *WindowController) applyMonitorGeometry(prevMode config.MonitorMode, cfg config.AppConfig) {
	wc.mu.Lock()
	wc.cancelSnapTimerLocked()
	win := wc.monitorWin
	wc.mu.Unlock()
	if win == nil || win.IsDestroyed() {
		return
	}

	curX, curY := win.Position()
	curW, curH := win.Size()
	newW, newH := winmgr.ScaledDimensions(cfg.Monitor.Mode, cfg.Monitor.Scale)
	displays := wc.currentDisplays()
	nx, ny, dispID := winmgr.AnchoredResizePosition(curX, curY, curW, curH, newW, newH, displays)

	wc.programmaticMove.Store(true)
	win.SetContentSize(newW, newH)
	win.SetPosition(nx, ny)
	time.AfterFunc(120*time.Millisecond, func() {
		wc.programmaticMove.Store(false)
	})

	wc.cfgStore.UpdateDebounced(200*time.Millisecond, func(c *config.AppConfig) {
		c.Monitor.Position = &config.WindowPos{X: nx, Y: ny}
		c.Monitor.Size = &config.WindowSize{Width: newW, Height: newH}
		c.Monitor.DisplayID = dispID
	})
}

func (wc *WindowController) ResetMonitorPosition() config.AppConfig {
	cfg := wc.cfgStore.Get()
	w, h := winmgr.ScaledDimensions(cfg.Monitor.Mode, cfg.Monitor.Scale)
	primary := mygo.Screen.PrimaryDisplay()
	wa := winmgr.Rect{
		X:      primary.WorkArea.X,
		Y:      primary.WorkArea.Y,
		Width:  primary.WorkArea.Width,
		Height: primary.WorkArea.Height,
	}
	x, y := winmgr.DefaultTopRightPosition(wa, w, h)

	wc.mu.Lock()
	wc.cancelSnapTimerLocked()
	win := wc.monitorWin
	wc.mu.Unlock()

	if win != nil && !win.IsDestroyed() {
		wc.programmaticMove.Store(true)
		win.SetContentSize(w, h)
		win.SetPosition(x, y)
		time.AfterFunc(120*time.Millisecond, func() {
			wc.programmaticMove.Store(false)
		})
	}

	updated, _ := wc.cfgStore.Update(func(c *config.AppConfig) {
		c.Monitor.Position = &config.WindowPos{X: x, Y: y}
		c.Monitor.DisplayID = primary.ID
	})
	wc.notifySync(updated)
	return updated
}

func (wc *WindowController) ReclampMonitorWindow() {
	wc.mu.Lock()
	win := wc.monitorWin
	wc.mu.Unlock()
	if win == nil || win.IsDestroyed() {
		return
	}
	cfg := wc.cfgStore.Get()
	w, h := winmgr.ScaledDimensions(cfg.Monitor.Mode, cfg.Monitor.Scale)
	px, py := win.Position()
	displays := wc.currentDisplays()
	nx, ny, dispID := winmgr.ClampToDisplays(px, py, w, h, cfg.Monitor.DisplayID, displays)
	if nx != px || ny != py {
		wc.programmaticMove.Store(true)
		win.SetPosition(nx, ny)
		time.AfterFunc(120*time.Millisecond, func() {
			wc.programmaticMove.Store(false)
		})
		wc.cfgStore.UpdateDebounced(200*time.Millisecond, func(c *config.AppConfig) {
			c.Monitor.Position = &config.WindowPos{X: nx, Y: ny}
			c.Monitor.DisplayID = dispID
		})
	}
}

func (wc *WindowController) OpenDashboard() {
	wc.mu.Lock()
	if wc.dashboardWin != nil && !wc.dashboardWin.IsDestroyed() {
		win := wc.dashboardWin
		wc.mu.Unlock()
		win.Show()
		win.Focus()
		wc.dashboardVisible.Store(true)
		return
	}

	cfg := wc.cfgStore.Get()
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           localizedDashboardTitle(cfg.General.Language),
		URL:             "/?view=dashboard",
		Width:           1120,
		Height:          720,
		MinWidth:        880,
		MinHeight:       560,
		BackgroundColor: "#0E0E11",
		StateKey:        "clash-prism-dashboard",
	})

	win.OnShow(func() {
		wc.dashboardVisible.Store(true)
		_ = MonitorTickEvent.Emit(win, wc.collector.Snapshot())
	})
	win.OnHide(func() {
		wc.dashboardVisible.Store(false)
	})
	win.OnClose(func(e *mygo.CloseEvent) {
		if wc.quitting.Load() {
			return
		}
		e.PreventDefault()
		win.Hide()
		wc.dashboardVisible.Store(false)
	})

	wc.dashboardWin = win
	wc.dashboardVisible.Store(true)
	wc.mu.Unlock()
	win.Show()
	win.Focus()
}

func (wc *WindowController) OpenSettings() {
	wc.OpenSettingsTab("")
}

func (wc *WindowController) OpenSettingsTab(tab string) {
	switch tab {
	case "appearance", "behavior", "data", "about":
	default:
		tab = ""
	}

	wc.mu.Lock()
	if wc.settingsWin != nil && !wc.settingsWin.IsDestroyed() {
		win := wc.settingsWin
		wc.mu.Unlock()
		win.Show()
		win.Focus()
		wc.settingsVisible.Store(true)
		wc.broadcastSettingsVisibility(true)
		if tab != "" {
			_ = SettingsTabEvent.Emit(win, SettingsTabPayload{Tab: tab})
		}
		_ = MonitorTickEvent.Emit(win, wc.collector.Snapshot())
		return
	}

	cfg := wc.cfgStore.Get()
	url := "/?view=settings"
	if tab != "" {
		url += "&tab=" + tab
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           localizedSettingsTitle(cfg.General.Language),
		URL:             url,
		Width:           540,
		Height:          660,
		MinWidth:        460,
		MinHeight:       520,
		BackgroundColor: "#0E0E11",
		StateKey:        "clash-prism-settings",
	})

	win.OnShow(func() {
		wc.settingsVisible.Store(true)
		wc.broadcastSettingsVisibility(true)
		_ = MonitorTickEvent.Emit(win, wc.collector.Snapshot())
	})
	win.OnHide(func() {
		wc.settingsVisible.Store(false)
		wc.broadcastSettingsVisibility(false)
	})
	win.OnClose(func(e *mygo.CloseEvent) {
		if wc.quitting.Load() {
			return
		}
		e.PreventDefault()
		win.Hide()
		wc.settingsVisible.Store(false)
		wc.broadcastSettingsVisibility(false)
	})

	wc.settingsWin = win
	wc.settingsVisible.Store(true)
	wc.mu.Unlock()
	win.Show()
	win.Focus()
	wc.broadcastSettingsVisibility(true)
}

func (wc *WindowController) CaptureMonitorPNG(outPath string) error {
	wc.mu.Lock()
	win := wc.monitorWin
	wc.mu.Unlock()
	if win == nil || win.IsDestroyed() {
		return os.ErrNotExist
	}
	pngBytes, err := win.CapturePage()
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, pngBytes, 0o644)
}

func (wc *WindowController) notifySync(cfg config.AppConfig) {
	_ = ConfigChangedEvent.Broadcast(cfg)
	wc.mu.Lock()
	dash := wc.dashboardWin
	set := wc.settingsWin
	cb := wc.onStateSync
	wc.mu.Unlock()
	if dash != nil && !dash.IsDestroyed() {
		dash.SetTitle(localizedDashboardTitle(cfg.General.Language))
	}
	if set != nil && !set.IsDestroyed() {
		set.SetTitle(localizedSettingsTitle(cfg.General.Language))
	}
	if cb != nil {
		cb(cfg)
	}
}
