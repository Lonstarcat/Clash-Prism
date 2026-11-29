package main

import (
	"log"
	"os"
	"runtime"

	"github.com/Lonstarcat/Clash-Prism/internal/collector"
	"github.com/Lonstarcat/Clash-Prism/internal/config"
	"github.com/Lonstarcat/Clash-Prism/internal/store"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	_ "github.com/egoist/mygo/locales/zh-Hant"
	mygoupdater "github.com/egoist/mygo/plugins/updater"
)

func main() {
	mygo.App.SetName(config.AppName)
	mygo.App.SetVersion(config.AppVersion)
	mygo.App.SetLanguages("en", "zh-Hans", "zh-Hant")

	// Start with automatic background checks disabled until persisted UpdateConfig
	// is applied in WhenReady.
	mygo.Use(mygoupdater.New(mygoupdater.Options{
		DisableAutomaticChecks: true,
	}))

	monitorSvc := &MonitorService{}
	connSvc := &ConnectionService{}
	dashSvc := &DashboardService{}
	updateSvc := &UpdateService{}

	mygo.Bind(monitorSvc)
	mygo.Bind(connSvc)
	mygo.Bind(dashSvc)
	mygo.Bind(updateSvc)

	var (
		cfgStore *config.Store
		dbStore  *store.Store
		col      *collector.Collector
		wc       *WindowController
		trayMgr  *TrayManager
		logFile  *os.File
	)

	mygo.App.WhenReady(func() {
		if !mygo.App.RequestSingleInstanceLock() {
			mygo.App.Quit()
			return
		}

		var err error
		cfgStore, err = config.NewStore("")
		if err != nil {
			log.Fatalf("init config store: %v", err)
		}

		if lf, lerr := os.OpenFile(cfgStore.LogPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); lerr == nil {
			logFile = lf
			log.SetOutput(logFile)
		}

		dbStore, err = store.Open(cfgStore.DatabasePath())
		if err != nil {
			log.Fatalf("init traffic database: %v", err)
		}

		col = collector.New(cfgStore, dbStore)
		wc = NewWindowController(cfgStore, col)
		updateMgr := NewUpdateManager(cfgStore, wc)

		monitorSvc.cfgStore = cfgStore
		monitorSvc.collector = col
		monitorSvc.wc = wc
		monitorSvc.updateMgr = updateMgr

		connSvc.cfgStore = cfgStore
		connSvc.collector = col
		connSvc.wc = wc

		dashSvc.dbStore = dbStore
		dashSvc.collector = col

		updateSvc.cfgStore = cfgStore
		updateSvc.wc = wc
		updateSvc.mgr = updateMgr

		cfg := cfgStore.Get()
		updateMgr.ApplyConfig(cfg.Updates)
		if runtime.GOOS == "darwin" && !cfg.General.ShowInDock {
			mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
		}

		wc.InitSystemListeners()

		var terr error
		trayMgr, terr = NewTrayManager(wc, cfgStore)
		if terr != nil {
			log.Printf("tray init warning: %v", terr)
		}

		wc.SetOnStateSync(func(updated config.AppConfig) {
			if trayMgr != nil {
				trayMgr.SyncConfig(updated)
			}
		})

		col.SetOnUpdate(func(snap collector.MonitorSnapshot) {
			wc.BroadcastSnapshot(snap)
			if trayMgr != nil {
				trayMgr.UpdateSpeed(snap)
			}
		})

		// Start single shared backend collector once
		col.Start()

		// Open floating monitor on first launch if enabled
		if cfg.Monitor.Enabled && cfg.Monitor.Visible {
			wc.ShowMonitor(false)
		}
	})

	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		if wc != nil {
			wc.ShowMonitor(true)
		}
	})

	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows && wc != nil {
			wc.OpenDashboard()
		}
	})

	mygo.App.OnWindowAllClosed(func() {
		// Keep running in menu bar / system tray for continuous background traffic stats.
	})

	mygo.App.OnBeforeQuit(func(_ *mygo.QuitEvent) {
		if wc != nil {
			wc.Cleanup()
		}
		if col != nil {
			col.Stop()
		}
		if cfgStore != nil {
			_ = cfgStore.Flush()
		}
		if dbStore != nil {
			_ = dbStore.Close()
		}
		if trayMgr != nil {
			trayMgr.Destroy()
		}
		if logFile != nil {
			_ = logFile.Close()
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
