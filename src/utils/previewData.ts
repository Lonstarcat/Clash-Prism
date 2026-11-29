import type { AppConfig, MonitorSnapshot, TrafficPoint } from "../mygo";

/**
 * Preview-only dataset strictly gated behind `?preview=1` URL query parameter
 * for visual regression screenshots of all 12 Mode × Theme combinations.
 * Never used in production mode to mask real Mihomo API errors.
 */
export function buildPreviewSnapshot(scenario = "normal"): MonitorSnapshot {
  const now = Math.floor(Date.now() / 1000);
  const history: TrafficPoint[] = [];
  const waveDown = [2.4, 3.1, 2.8, 5.4, 5.1, 7.6, 5.2, 4.9, 6.2, 4.7, 8.8, 9.5, 6.9, 5.4, 7.8, 8.7, 7.1, 6.2, 9.2, 10.6, 12.8];
  const waveUp = [0.3, 0.5, 0.4, 0.8, 0.7, 1.1, 0.6, 0.7, 0.9, 0.6, 1.3, 1.2, 0.9, 0.8, 1.1, 1.0, 0.9, 1.2, 1.1, 0.9, 0.82];

  for (let i = 0; i < 60; i++) {
    const idx = Math.floor((i / 60) * waveDown.length);
    const jitter = ((i * 17) % 7) * 0.04;
    history.push({
      ts: now - (60 - i),
      down: scenario === "zero" || scenario === "offline" ? 0 : Math.round((waveDown[idx] + jitter) * 1024 * 1024),
      up: scenario === "zero" || scenario === "offline" ? 0 : Math.round((waveUp[idx] + jitter * 0.2) * 1024 * 1024),
      valid: scenario !== "offline",
    });
  }

  const isLong = scenario === "long";
  const isOffline = scenario === "offline";
  const isExpired = scenario === "expired";
  const isZero = scenario === "zero";

  return {
    status: isOffline ? "disconnected" : "running",
    stale: isOffline,
    lastUpdatedAt: now,
    errorMessage: isOffline ? "Mihomo / Clash Verge Rev not reachable" : "",
    coreVersion: "Mihomo v1.19.1",
    endpoint: "unix:///tmp/verge/verge-mihomo.sock",
    downSpeed: isOffline || isZero ? 0 : Math.round(8.24 * 1024 * 1024),
    upSpeed: isOffline || isZero ? 0 : Math.round(124 * 1024),
    history,
    activeConnections: isOffline ? 0 : 128,
    memoryBytes: isOffline ? -1 : 86 * 1024 * 1024,
    sessionDownload: Math.round(3.82 * 1024 ** 3),
    sessionUpload: Math.round(682 * 1024 ** 2),
    todayDownload: Math.round(2.41 * 1024 ** 3),
    todayUpload: Math.round(418 * 1024 ** 2),
    proxyMode: "rule",
    tunState: isOffline ? "unknown" : "on",
    systemProxyState: isOffline ? "off" : "on",
    proxy: {
      selectedGroup: "PROXY",
      groupType: "Selector",
      resolvedNode: isLong
        ? "Japan Tokyo Enterprise IPLC Ultra-Low-Latency Premium Node 03"
        : "Hong Kong 01",
      chain: ["PROXY", "Auto Select", isLong ? "Japan Tokyo Enterprise IPLC Ultra-Low-Latency Premium Node 03" : "Hong Kong 01"],
      latencyMs: isOffline ? -1 : 32,
      latencyAvailable: !isOffline,
      isDynamic: false,
      isDirect: false,
      isReject: false,
      activeNodes: isOffline ? [] : ["Hong Kong 01"],
      availableGroups: ["PROXY", "Auto Select", "Streaming", "GLOBAL"],
    },
    subscription: {
      id: "sub-a",
      name: isLong ? "Obsidian Global High-Speed Multi-Region Subscription Plan" : "Provider A",
      source: "verge-profile",
      available: scenario !== "nosub",
      hasQuota: scenario !== "nosub",
      isUnlimited: false,
      upload: 24 * 1024 ** 3,
      download: 104 * 1024 ** 3,
      used: 128 * 1024 ** 3,
      total: 500 * 1024 ** 3,
      remaining: 372 * 1024 ** 3,
      usagePercent: 25.6,
      overQuota: false,
      hasExpiry: scenario !== "nosub",
      expireUnix: isExpired ? now - 86400 * 5 : now + 86400 * 185,
      expireDate: isExpired ? "2026-11-23" : "2027-06-01",
      isExpired,
      daysRemaining: isExpired ? -5 : 185,
    },
    availableSubscriptions: [],
  };
}

export function buildPreviewConfig(params: URLSearchParams): AppConfig {
  const mode = (params.get("mode") as AppConfig["monitor"]["mode"]) || "compact";
  const theme = (params.get("theme") as AppConfig["monitor"]["theme"]) || "obsidian";
  const accent = (params.get("accent") as AppConfig["monitor"]["accentColor"]) || "default";
  const lang = params.get("lang") || "zh-CN";
  const locked = params.get("locked") === "1";
  const pinned = params.get("pinned") !== "0";

  return {
    schemaVersion: 1,
    monitor: {
      enabled: true,
      visible: true,
      mode,
      locked,
      alwaysOnTop: pinned,
      snapToEdges: params.get("snap") !== "0",
      snapThreshold: 18,
      clickThrough: params.get("clickThrough") === "1",
      theme,
      darkTheme: "obsidian",
      lightTheme: "crystal",
      accentColor: accent,
      opacity: 1,
      scale: 1,
      position: null,
      size: null,
      displayId: 0,
      selectedProxyGroup: "auto",
      selectedSubscription: "auto",
      refreshInterval: 1000,
      chartHistorySeconds: 60,
      fields: {
        showLatency: true,
        showSubscription: true,
        showRemainingQuota: params.get("remaining") === "1",
        showRuntimeBadges: true,
        showMemory: true,
        showConnections: true,
        showTotals: true,
        showExpiry: true,
      },
    },
    connection: {
      mode: "auto",
      endpoint: "http://127.0.0.1:9097",
      secret: "",
      autoDiscoverVerge: true,
    },
    general: {
      language: lang,
      showInDock: false,
      launchAtLogin: false,
      showTraySpeed: true,
    },
    updates: {
      autoCheck: true,
      autoDownload: false,
      includePrereleases: false,
    },
  };
}
