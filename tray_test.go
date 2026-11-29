package main

import "testing"

func TestFormatCompactRate(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0B/s"},
		{512, "512B/s"},
		{15 * 1024, "15.0K"},
		{256 * 1024, "256K"},
		{8598323, "8.2M"},
		{1342177280, "1.25G"},
	}
	for _, tc := range cases {
		if got := formatCompactRate(tc.in); got != tc.want {
			t.Errorf("formatCompactRate(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestToggleMonitorLabel(t *testing.T) {
	en := getTrayStrings("en")
	if got := toggleMonitorLabel(true, en); got != "Hide Monitor" {
		t.Fatalf("got %q", got)
	}
	if got := toggleMonitorLabel(false, en); got != "Show Monitor" {
		t.Fatalf("got %q", got)
	}
	zh := getTrayStrings("zh-CN")
	if got := toggleMonitorLabel(true, zh); got != "隐藏悬浮监控器" {
		t.Fatalf("got %q", got)
	}
	if got := toggleMonitorLabel(false, zh); got != "显示悬浮监控器" {
		t.Fatalf("got %q", got)
	}
	if zh.quit != "退出 Clash Prism" || zh.modeCompact != "紧凑监控" || zh.clickThrough != "穿透模式" || zh.snapToEdges != "边缘磁吸吸附" || zh.checkUpdates != "检查更新…" {
		t.Fatalf("unexpected zh tray labels: %+v", zh)
	}
	if en.clickThrough != "Click-Through Mode" || en.snapToEdges != "Snap to Screen Edges" || en.checkUpdates != "Check for Updates…" {
		t.Fatalf("unexpected en tray labels: %+v", en)
	}
}

func TestResolveLangFromCandidates(t *testing.T) {
	cases := []struct {
		name       string
		pref       string
		candidates []string
		want       string
	}{
		{"explicit zh-CN", "zh-CN", []string{"en-US"}, "zh-CN"},
		{"explicit en", "en", []string{"zh-Hans-CN"}, "en"},
		{"windows zh-Hans-CN first", "system", []string{"zh-Hans-CN", "en-US"}, "zh-CN"},
		{"windows zh-CN", "system", []string{"zh-CN"}, "zh-CN"},
		{"windows zh-Hant-TW", "system", []string{"zh-Hant-TW", "en-US"}, "zh-CN"},
		{"english preferred over chinese", "system", []string{"en-US", "zh-Hans-CN"}, "en"},
		{"skip empty and POSIX", "system", []string{"", "C.UTF-8", "zh_CN.UTF-8"}, "zh-CN"},
		{"fallback en when empty", "system", nil, "en"},
	}
	for _, tc := range cases {
		if got := resolveLangFromCandidates(tc.pref, tc.candidates); got != tc.want {
			t.Errorf("%s: resolveLangFromCandidates(%q, %v) = %q, want %q", tc.name, tc.pref, tc.candidates, got, tc.want)
		}
	}
}
