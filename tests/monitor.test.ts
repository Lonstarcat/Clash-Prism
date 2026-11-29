import { describe, expect, test } from "bun:test";
import {
  clampPercent,
  formatBytes,
  formatLatency,
  formatQuotaPair,
  formatSpeed,
  latencyTone,
} from "../src/utils/format";
import { resolveTheme, THEME_LIST, ACCENT_LIST } from "../src/theme/theme";
import { formatGroupTypeLabel, formatProxyModeLabel, getDict, resolveLang } from "../src/i18n";
import { nextMonitorMode } from "../src/components/WindowControls";
import { buildPreviewConfig, buildPreviewSnapshot } from "../src/utils/previewData";
import { createChartScaleState, niceAxisCeiling, stepChartScale } from "../src/utils/chartScale";

describe("Traffic formatting & stability", () => {
  test("formatSpeed handles zero, KB/s, MB/s, GB/s", () => {
    expect(formatSpeed(0).full).toBe("0 B/s");
    expect(formatSpeed(124 * 1024).full).toBe("124 KB/s");
    expect(formatSpeed(8.24 * 1024 * 1024).full).toBe("8.24 MB/s");
    expect(formatSpeed(1.5 * 1024 ** 3).full).toBe("1.50 GB/s");
    expect(formatSpeed(-100).full).toBe("0 B/s");
  });

  test("formatBytes never fakes negative/unknown values as 0", () => {
    expect(formatBytes(-1)).toBe("—");
    expect(formatBytes(0)).toBe("0 B");
    expect(formatBytes(86 * 1024 * 1024)).toBe("86.0 MB");
    expect(formatBytes(3.82 * 1024 ** 3)).toBe("3.82 GB");
  });

  test("formatQuotaPair shares unit cleanly", () => {
    expect(formatQuotaPair(128 * 1024 ** 3, 500 * 1024 ** 3)).toBe("128 / 500 GB");
    expect(formatQuotaPair(1.25 * 1024 ** 4, 2 * 1024 ** 4)).toBe("1.25 / 2.00 TB");
  });

  test("formatLatency and tone handle unavailable latency without faking 0ms", () => {
    expect(formatLatency(-1, false)).toBe("—");
    expect(formatLatency(0, true)).toBe("—");
    expect(formatLatency(32, true)).toBe("32 ms");
    expect(latencyTone(32, true)).toBe("good");
    expect(latencyTone(220, true)).toBe("warn");
    expect(latencyTone(550, true)).toBe("bad");
    expect(latencyTone(-1, false)).toBe("muted");
  });

  test("clampPercent bounds progress bar width safely", () => {
    expect(clampPercent(-1)).toBe(0);
    expect(clampPercent(25.6)).toBe(25.6);
    expect(clampPercent(145)).toBe(100);
  });
});

describe("Obsidian Prism themes & accents", () => {
  test("ships all 4 core themes and 6 accent colors", () => {
    expect(THEME_LIST.map((t) => t.id)).toEqual(["obsidian", "warm", "crystal", "alabaster"]);
    expect(ACCENT_LIST.map((a) => a.id)).toEqual(["default", "cobalt", "iris", "amber", "mono", "prism"]);
  });

  test("resolveTheme handles explicit and system-follow pairs", () => {
    expect(resolveTheme("obsidian", "obsidian", "crystal", false)).toBe("obsidian");
    expect(resolveTheme("warm", "obsidian", "crystal", false)).toBe("warm");
    expect(resolveTheme("crystal", "obsidian", "crystal", true)).toBe("crystal");
    expect(resolveTheme("alabaster", "obsidian", "crystal", true)).toBe("alabaster");
    expect(resolveTheme("system", "warm", "alabaster", true)).toBe("warm");
    expect(resolveTheme("system", "warm", "alabaster", false)).toBe("alabaster");
  });
});

describe("i18n & preview scenarios", () => {
  test("zh-CN and en dictionaries have identical key coverage and localized labels", () => {
    const zh = getDict("zh-CN");
    const en = getDict("en");
    const zhKeys = Object.keys(zh).sort();
    const enKeys = Object.keys(en).sort();
    expect(zhKeys).toEqual(enKeys);
    expect(zh.downloadCaps).toBe("下载");
    expect(zh.uploadCaps).toBe("上传");
    expect(zh.chartNow).toBe("现在");
    expect(en.downloadCaps).toBe("DOWNLOAD");
    expect(en.uploadCaps).toBe("UPLOAD");
    expect(formatProxyModeLabel("rule", zh)).toBe("规则");
    expect(formatProxyModeLabel("rule", en)).toBe("RULE");
    expect(formatGroupTypeLabel("Selector", zh)).toBe("手动选择");
    expect(formatGroupTypeLabel("Selector", en)).toBe("Selector");
  });

  test("nextMonitorMode cycles cleanly across all three display modes", () => {
    expect(nextMonitorMode("minimal")).toBe("compact");
    expect(nextMonitorMode("compact")).toBe("full");
    expect(nextMonitorMode("full")).toBe("minimal");
  });

  test("resolveLang honors explicit preference and Windows system locales", () => {
    expect(resolveLang("zh-CN", "en-US")).toBe("zh-CN");
    expect(resolveLang("en", "zh-Hans-CN")).toBe("en");
    expect(resolveLang("system", "zh-Hans-CN")).toBe("zh-CN");
    expect(resolveLang("system", "zh-CN")).toBe("zh-CN");
    expect(resolveLang("system", "zh-Hant-TW")).toBe("zh-CN");
    expect(resolveLang("system", "en-US")).toBe("en");
    expect(resolveLang("system", "C.UTF-8")).toBe("en");
  });

  test("preview scenarios cover normal, long, zero, offline, expired, nosub", () => {
    const normal = buildPreviewSnapshot("normal");
    expect(normal.status).toBe("running");
    expect(normal.history.length).toBe(60);

    const offline = buildPreviewSnapshot("offline");
    expect(offline.status).toBe("disconnected");
    expect(offline.stale).toBe(true);
    expect(offline.proxy.latencyAvailable).toBe(false);

    const expired = buildPreviewSnapshot("expired");
    expect(expired.subscription.isExpired).toBe(true);

    const nosub = buildPreviewSnapshot("nosub");
    expect(nosub.subscription.available).toBe(false);

    const cfg = buildPreviewConfig(new URLSearchParams("mode=minimal&theme=warm&locked=1&pinned=0&clickThrough=1"));
    expect(cfg.monitor.mode).toBe("minimal");
    expect(cfg.monitor.locked).toBe(true);
    expect(cfg.monitor.alwaysOnTop).toBe(false);
    expect(cfg.monitor.snapToEdges).toBe(true);
    expect(cfg.monitor.snapThreshold).toBe(18);
    expect(cfg.monitor.clickThrough).toBe(true);
    expect(cfg.updates.autoCheck).toBe(true);
  });
});

describe("Chart Y-axis hysteresis stability", () => {
  test("rounds ceilings cleanly and expands immediately on new spikes", () => {
    const MB = 1024 * 1024;
    expect(niceAxisCeiling(0)).toBe(64 * 1024);
    expect(niceAxisCeiling(2 * MB * 1.12)).toBe(2.5 * MB);
    expect(niceAxisCeiling(16 * MB * 1.12)).toBe(20 * MB);

    let state = createChartScaleState(2 * MB);
    expect(state.ceiling).toBe(2.5 * MB);

    // A sudden 16 MB/s spike expands immediately on the very next sample.
    state = stepChartScale(state, 16 * MB);
    expect(state.ceiling).toBe(20 * MB);
    expect(state.lowTicks).toBe(0);
  });

  test("holds ceiling steady when an old 16 MB/s peak leaves a 2 MB/s window, then decays smoothly", () => {
    const MB = 1024 * 1024;
    let state = createChartScaleState(16 * MB);
    const highCeiling = state.ceiling;
    expect(highCeiling).toBe(20 * MB);

    // Peak exits the 60s window; current steady download is 2 MB/s.
    // On the first 4 samples (holdTicks=5), ceiling stays completely steady (0px jump!).
    for (let i = 0; i < 4; i++) {
      state = stepChartScale(state, 2 * MB);
      expect(state.ceiling).toBe(highCeiling);
    }

    // Subsequent consecutive low samples smoothly decay toward 2.5 MB/s instead of snapping in 1 tick.
    state = stepChartScale(state, 2 * MB);
    expect(state.ceiling).toBeLessThan(highCeiling);
    expect(state.ceiling).toBeGreaterThan(2.5 * MB);

    for (let i = 0; i < 25; i++) {
      state = stepChartScale(state, 2 * MB);
    }
    expect(state.ceiling).toBe(2.5 * MB);
  });
});
