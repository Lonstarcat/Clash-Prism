package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefaultConfigValues(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Monitor.Mode != ModeCompact {
		t.Fatalf("expected default mode compact, got %s", cfg.Monitor.Mode)
	}
	if cfg.Monitor.Theme != ThemeObsidian {
		t.Fatalf("expected default theme obsidian, got %s", cfg.Monitor.Theme)
	}
	if cfg.Monitor.Locked {
		t.Fatalf("expected default locked=false")
	}
	if !cfg.Monitor.AlwaysOnTop {
		t.Fatalf("expected default alwaysOnTop=true")
	}
	if cfg.Monitor.Opacity != 1.0 || cfg.Monitor.Scale != 1.0 {
		t.Fatalf("unexpected default opacity/scale: %v/%v", cfg.Monitor.Opacity, cfg.Monitor.Scale)
	}
	if cfg.Monitor.ChartHistorySeconds != 60 || cfg.Monitor.RefreshInterval != 1000 {
		t.Fatalf("unexpected default chart/refresh: %v/%v", cfg.Monitor.ChartHistorySeconds, cfg.Monitor.RefreshInterval)
	}
	if cfg.General.ShowInDock {
		t.Fatalf("expected default showInDock=false")
	}
	if cfg.Monitor.Fields.ShowRemainingQuota {
		t.Fatalf("expected default showRemainingQuota=false")
	}
	if !cfg.Monitor.SnapToEdges || cfg.Monitor.SnapThreshold != DefaultSnapThreshold {
		t.Fatalf("expected default snapToEdges=true threshold=%d, got %v/%d", DefaultSnapThreshold, cfg.Monitor.SnapToEdges, cfg.Monitor.SnapThreshold)
	}
	if cfg.Monitor.ClickThrough {
		t.Fatalf("expected default clickThrough=false")
	}
	if !cfg.Updates.AutoCheck || cfg.Updates.AutoDownload || cfg.Updates.IncludePrereleases {
		t.Fatalf("unexpected default update config: %+v", cfg.Updates)
	}
}

func TestIsolatedDataDirectory(t *testing.T) {
	t.Setenv("CLASH_PRISM_DATA_DIR", "")
	dir, err := ResolveDataDir("")
	if err != nil {
		t.Fatalf("ResolveDataDir error: %v", err)
	}
	if filepath.Base(dir) != AppName {
		t.Fatalf("expected dir base %q, got %q", AppName, dir)
	}
	if strings.Contains(strings.ToLower(dir), "clash traffic") || strings.Contains(strings.ToLower(dir), "clash-traffic") {
		t.Fatalf("data directory must be isolated from Clash Traffic, got %q", dir)
	}
}

func TestBackwardCompatAndSanitize(t *testing.T) {
	tmp := t.TempDir()
	// Partial JSON missing newer fields & containing out-of-range values
	partial := `{"monitor":{"mode":"full","opacity":0.1,"scale":3.0,"theme":"unknown","chartHistorySeconds":999}}`
	if err := os.WriteFile(filepath.Join(tmp, ConfigFile), []byte(partial), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore(tmp)
	if err != nil {
		t.Fatal(err)
	}
	cfg := st.Get()
	if cfg.Monitor.Mode != ModeFull {
		t.Fatalf("expected mode full, got %s", cfg.Monitor.Mode)
	}
	if cfg.Monitor.Opacity != 0.45 {
		t.Fatalf("expected clamped opacity 0.45, got %v", cfg.Monitor.Opacity)
	}
	if cfg.Monitor.Scale != 1.5 {
		t.Fatalf("expected clamped scale 1.5, got %v", cfg.Monitor.Scale)
	}
	if cfg.Monitor.Theme != ThemeObsidian {
		t.Fatalf("expected fallback theme obsidian, got %s", cfg.Monitor.Theme)
	}
	if cfg.Monitor.ChartHistorySeconds != 60 {
		t.Fatalf("expected fallback chartHistory 60, got %d", cfg.Monitor.ChartHistorySeconds)
	}
	if !cfg.Monitor.AlwaysOnTop {
		t.Fatalf("missing alwaysOnTop should inherit safe default true")
	}
	if !cfg.Monitor.SnapToEdges || cfg.Monitor.SnapThreshold != DefaultSnapThreshold {
		t.Fatalf("missing snap config should inherit safe defaults, got %v/%d", cfg.Monitor.SnapToEdges, cfg.Monitor.SnapThreshold)
	}
	if cfg.Monitor.ClickThrough {
		t.Fatalf("missing clickThrough should inherit safe default false")
	}
	if !cfg.Updates.AutoCheck {
		t.Fatalf("missing updates.autoCheck should inherit safe default true")
	}
}

func TestSanitizeSnapThreshold(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Monitor.SnapThreshold = 999
	cfg.Sanitize()
	if cfg.Monitor.SnapThreshold != 48 {
		t.Fatalf("expected clamped snapThreshold 48, got %d", cfg.Monitor.SnapThreshold)
	}

	cfg.Monitor.SnapThreshold = 2
	cfg.Sanitize()
	if cfg.Monitor.SnapThreshold != 8 {
		t.Fatalf("expected clamped snapThreshold 8, got %d", cfg.Monitor.SnapThreshold)
	}
}

func TestCorruptConfigRecovery(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, ConfigFile), []byte("{corrupt json!!!"), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore(tmp)
	if err != nil {
		t.Fatalf("expected corrupt config recovery, got err: %v", err)
	}
	if st.Get().Monitor.Mode != ModeCompact {
		t.Fatalf("expected defaults restored after corruption")
	}
	entries, _ := os.ReadDir(tmp)
	foundBackup := false
	for _, e := range entries {
		if strings.Contains(e.Name(), ".corrupt.") {
			foundBackup = true
		}
	}
	if !foundBackup {
		t.Fatalf("expected corrupt config backup file to be preserved")
	}
}

func TestLockAndAlwaysOnTopIndependence(t *testing.T) {
	st, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// All 4 combinations must remain independent
	combos := [][2]bool{
		{false, false},
		{false, true},
		{true, false},
		{true, true},
	}
	for _, pair := range combos {
		updated, err := st.Update(func(c *AppConfig) {
			c.Monitor.Locked = pair[0]
			c.Monitor.AlwaysOnTop = pair[1]
		})
		if err != nil {
			t.Fatal(err)
		}
		if updated.Monitor.Locked != pair[0] || updated.Monitor.AlwaysOnTop != pair[1] {
			t.Fatalf("expected (%v,%v), got (%v,%v)", pair[0], pair[1], updated.Monitor.Locked, updated.Monitor.AlwaysOnTop)
		}
	}
}

func TestDebouncedSave(t *testing.T) {
	tmp := t.TempDir()
	st, err := NewStore(tmp)
	if err != nil {
		t.Fatal(err)
	}
	st.UpdateDebounced(30*time.Millisecond, func(c *AppConfig) {
		c.Monitor.Position = &WindowPos{X: 120, Y: 48}
	})
	if err := st.Flush(); err != nil {
		t.Fatal(err)
	}
	st2, err := NewStore(tmp)
	if err != nil {
		t.Fatal(err)
	}
	pos := st2.Get().Monitor.Position
	if pos == nil || pos.X != 120 || pos.Y != 48 {
		t.Fatalf("expected persisted pos (120,48), got %+v", pos)
	}
}
