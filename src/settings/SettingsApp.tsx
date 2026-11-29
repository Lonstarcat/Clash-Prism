import { useEffect, useRef, useState } from "preact/hooks";
import {
  ConnectionService,
  MonitorService,
  UpdateService,
  events,
  type MonitorFields,
  type UpdateStatus,
} from "../mygo";
import { useAppState } from "../hooks/useAppState";
import { ACCENT_LIST, THEME_LIST, type AccentName, type MonitorMode, type ThemeName } from "../theme/theme";
import { BrandIcon } from "../components/Icons";
import { ControllerGuideModal } from "../components/ControllerGuideModal";
import "../monitor/monitor.css";
import "./settings.css";

type TabKey = "appearance" | "behavior" | "data" | "about";

function parseInitialTab(): TabKey {
  if (typeof window === "undefined") return "appearance";
  const t = new URLSearchParams(window.location.search).get("tab");
  if (t === "appearance" || t === "behavior" || t === "data" || t === "about") {
    return t;
  }
  return "appearance";
}

export function SettingsApp() {
  const { config, snapshot, systemInfo, lang, dict, isPreview, setConfigLocal } = useAppState();
  const [tab, setTab] = useState<TabKey>(() => parseInitialTab());
  const [endpoint, setEndpoint] = useState("");
  const [secret, setSecret] = useState("");
  const [connMode, setConnMode] = useState("auto");
  const [testMsg, setTestMsg] = useState<string>("");
  const [testing, setTesting] = useState(false);
  const [guideDismissed, setGuideDismissed] = useState(false);
  const [reconnecting, setReconnecting] = useState(false);
  const [updateStatus, setUpdateStatus] = useState<UpdateStatus | null>(null);
  const msgTimerRef = useRef<number | null>(null);
  const reconnectTimerRef = useRef<number | null>(null);
  const prevStatusRef = useRef<string | undefined>(undefined);

  const showTempMsg = (msg: string, durationMs = 3000) => {
    if (msgTimerRef.current !== null) {
      window.clearTimeout(msgTimerRef.current);
    }
    setTestMsg(msg);
    msgTimerRef.current = window.setTimeout(() => {
      setTestMsg("");
      msgTimerRef.current = null;
    }, durationMs);
  };

  useEffect(() => {
    return () => {
      if (msgTimerRef.current !== null) {
        window.clearTimeout(msgTimerRef.current);
      }
      if (reconnectTimerRef.current !== null) {
        window.clearTimeout(reconnectTimerRef.current);
      }
    };
  }, []);

  useEffect(() => {
    if (isPreview) return;
    return events.settingsTab.on((payload) => {
      const t = payload.tab;
      if (t === "appearance" || t === "behavior" || t === "data" || t === "about") {
        setTab(t);
        if (t === "data") {
          setGuideDismissed(true);
        }
      }
    });
  }, [isPreview]);

  const status = snapshot?.status;
  const needsControllerGuide =
    !isPreview &&
    snapshot !== null &&
    (status === "disconnected" ||
      status === "unauthorized" ||
      (reconnecting && (status === "reconnecting" || status === "connecting")));

  useEffect(() => {
    const prev = prevStatusRef.current;
    prevStatusRef.current = status;

    if (status === "running") {
      setGuideDismissed(false);
      setReconnecting(false);
      if (reconnectTimerRef.current !== null) {
        window.clearTimeout(reconnectTimerRef.current);
        reconnectTimerRef.current = null;
      }
    } else if (
      reconnecting &&
      (prev === "reconnecting" || prev === "connecting") &&
      (status === "disconnected" || status === "unauthorized")
    ) {
      setReconnecting(false);
      if (reconnectTimerRef.current !== null) {
        window.clearTimeout(reconnectTimerRef.current);
        reconnectTimerRef.current = null;
      }
    }
  }, [status, reconnecting]);

  useEffect(() => {
    if (config) {
      setEndpoint(config.connection.endpoint);
      setSecret(config.connection.secret);
      setConnMode(config.connection.mode);
    }
  }, [config?.connection.endpoint, config?.connection.mode]);

  useEffect(() => {
    if (isPreview) return;
    let alive = true;
    UpdateService.getStatus()
      .then((st) => {
        if (alive) setUpdateStatus(st);
      })
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, [
    isPreview,
    tab,
    config?.updates.autoCheck,
    config?.updates.autoDownload,
    config?.updates.includePrereleases,
  ]);

  if (!config) {
    return (
      <div class="cp-settings-root" style={{ alignItems: "center", justifyContent: "center" }}>
        <span style={{ color: "var(--cp-text-muted)", fontSize: "13px" }}>{dict.statusConnecting}</span>
      </div>
    );
  }

  const m = config.monitor;
  const g = config.general;

  const updateMode = async (mode: MonitorMode) => {
    setConfigLocal(await MonitorService.setMode(mode));
  };

  const updateTheme = async (theme: ThemeName) => {
    setConfigLocal(await MonitorService.setTheme(theme));
  };

  const updateAccent = async (accent: AccentName) => {
    setConfigLocal(await MonitorService.setAccentColor(accent));
  };

  const updateMonitorField = async (key: keyof MonitorFields, val: boolean) => {
    const next = { ...m, fields: { ...m.fields, [key]: val } };
    setConfigLocal(await MonitorService.updateMonitorSettings(next));
  };

  const themeDisplayName = (id: ThemeName): string => {
    const found = THEME_LIST.find((t) => t.id === id);
    if (!found) return id;
    return lang === "zh-CN" ? found.nameZh : found.nameEn;
  };

  const handleTestConn = async () => {
    setTesting(true);
    setTestMsg("");
    try {
      const res = await ConnectionService.testConnection(endpoint, secret);
      showTempMsg(
        res.ok
          ? dict.testConnOk.replace("{ver}", res.version || "Mihomo")
          : dict.testConnFail.replace("{err}", res.error || dict.unknownError),
        5000
      );
    } catch (err) {
      showTempMsg(dict.testConnFail.replace("{err}", String(err)), 5000);
    } finally {
      setTesting(false);
    }
  };

  const handleSaveConn = async () => {
    const updated = await ConnectionService.updateConnection({
      mode: connMode,
      endpoint,
      secret,
      autoDiscoverVerge: connMode === "auto",
    });
    setConfigLocal(updated);
    showTempMsg(dict.savedReconnecting, 3000);
  };

  const handleSaveUpdates = async (override: Partial<typeof config.updates>) => {
    const next = {
      ...config.updates,
      ...override,
    };
    const updated = await UpdateService.updateSettings(next);
    setConfigLocal(updated);
    if (!isPreview) {
      UpdateService.getStatus().then(setUpdateStatus).catch(() => {});
    }
  };

  const shortcutLabel =
    systemInfo?.platform === "darwin"
      ? "⌘⌥P"
      : systemInfo?.clickThroughShortcut?.replace("CmdOrCtrl", "Ctrl") || "Ctrl+Alt+P";

  const groups = snapshot?.proxy.availableGroups || [];
  const subs = snapshot?.availableSubscriptions || [];

  return (
    <div class="cp-settings-root">
      <div class="cp-settings-topbar">
        <div class="cp-brand">
          <BrandIcon size={22} />
          <span class="cp-brand-title" style={{ fontSize: "14px" }}>{dict.settingsTitle}</span>
        </div>
        <button type="button" class="cp-btn" onClick={() => void MonitorService.openDashboard()}>
          {dict.openDashboard}
        </button>
      </div>

      <div class="cp-settings-tabs" role="tablist">
        {(["appearance", "behavior", "data", "about"] as TabKey[]).map((k) => {
          const labels: Record<TabKey, string> = {
            appearance: dict.tabAppearance,
            behavior: dict.tabBehavior,
            data: dict.tabData,
            about: dict.tabAbout,
          };
          return (
            <button
              key={k}
              type="button"
              role="tab"
              aria-selected={tab === k}
              class={`cp-tab-btn ${tab === k ? "is-active" : ""}`}
              onClick={() => setTab(k)}
            >
              {labels[k]}
            </button>
          );
        })}
      </div>

      <div class="cp-settings-scroll">
        {tab === "appearance" && (
          <>
            <div class="cp-section">
              <h3 class="cp-section-title">{dict.monitorMode}</h3>
              <div class="cp-mode-cards">
                {(["minimal", "compact", "full"] as MonitorMode[]).map((mode) => {
                  const lbl = mode === "minimal" ? dict.modeMinimal : mode === "compact" ? dict.modeCompact : dict.modeFull;
                  return (
                    <button
                      key={mode}
                      type="button"
                      class={`cp-choice-card ${m.mode === mode ? "is-active" : ""}`}
                      onClick={() => void updateMode(mode)}
                    >
                      <span>{lbl}</span>
                    </button>
                  );
                })}
              </div>
            </div>

            <div class="cp-section">
              <h3 class="cp-section-title">{dict.themeLabel}</h3>
              <div class="cp-theme-grid">
                {THEME_LIST.map((t) => (
                  <button
                    key={t.id}
                    type="button"
                    class={`cp-theme-card ${m.theme === t.id ? "is-active" : ""}`}
                    onClick={() => void updateTheme(t.id)}
                  >
                    <div class="cp-row-text">
                      <span class="cp-row-title">{lang === "zh-CN" ? t.nameZh : t.nameEn}</span>
                      <span class="cp-row-desc tabular-nums">{t.bg} / {t.accent}</span>
                    </div>
                    <div class="cp-theme-swatch" style={{ background: t.bg }}>
                      <span class="cp-theme-swatch-dot" style={{ background: t.accent }} />
                    </div>
                  </button>
                ))}
                <button
                  type="button"
                  class={`cp-theme-card ${m.theme === "system" ? "is-active" : ""}`}
                  style={{ gridColumn: "span 2" }}
                  onClick={() => void updateTheme("system")}
                >
                  <div class="cp-row-text">
                    <span class="cp-row-title">{dict.themeSystem}</span>
                    <span class="cp-row-desc">
                      {themeDisplayName(m.darkTheme)} / {themeDisplayName(m.lightTheme)}
                    </span>
                  </div>
                </button>
              </div>

              {m.theme === "system" && (
                <div class="cp-row" style={{ marginTop: "4px" }}>
                  <select
                    class="cp-select"
                    value={m.darkTheme}
                    onChange={async (e) => {
                      setConfigLocal(await MonitorService.setSystemThemePair(e.currentTarget.value, m.lightTheme));
                    }}
                  >
                    <option value="obsidian">{dict.darkPair}: {themeDisplayName("obsidian")}</option>
                    <option value="warm">{dict.darkPair}: {themeDisplayName("warm")}</option>
                  </select>
                  <select
                    class="cp-select"
                    value={m.lightTheme}
                    onChange={async (e) => {
                      setConfigLocal(await MonitorService.setSystemThemePair(m.darkTheme, e.currentTarget.value));
                    }}
                  >
                    <option value="crystal">{dict.lightPair}: {themeDisplayName("crystal")}</option>
                    <option value="alabaster">{dict.lightPair}: {themeDisplayName("alabaster")}</option>
                  </select>
                </div>
              )}
            </div>

            <div class="cp-section">
              <h3 class="cp-section-title">{dict.accentLabel}</h3>
              <div class="cp-accent-row">
                {ACCENT_LIST.map((a) => (
                  <button
                    key={a.id}
                    type="button"
                    class={`cp-accent-btn ${m.accentColor === a.id ? "is-active" : ""}`}
                    onClick={() => void updateAccent(a.id)}
                  >
                    <span class="cp-accent-dot" style={{ background: a.swatch }} />
                    <span>{lang === "zh-CN" ? a.nameZh : a.nameEn}</span>
                  </button>
                ))}
              </div>
            </div>

            <div class="cp-section">
              <div class="cp-row">
                <div class="cp-row-text">
                  <span class="cp-row-title">{dict.opacityLabel}</span>
                  <span class="cp-row-desc tabular-nums">{Math.round(m.opacity * 100)}%</span>
                </div>
                <input
                  type="range"
                  class="cp-range"
                  min="50"
                  max="100"
                  step="5"
                  value={Math.round(m.opacity * 100)}
                  onInput={async (e) => {
                    const v = Number(e.currentTarget.value) / 100;
                    setConfigLocal(await MonitorService.setOpacity(v));
                  }}
                />
              </div>

              <div class="cp-row">
                <div class="cp-row-text">
                  <span class="cp-row-title">{dict.scaleLabel}</span>
                  <span class="cp-row-desc tabular-nums">{Math.round(m.scale * 100)}%</span>
                </div>
                <input
                  type="range"
                  class="cp-range"
                  min="80"
                  max="130"
                  step="5"
                  value={Math.round(m.scale * 100)}
                  onInput={async (e) => {
                    const v = Number(e.currentTarget.value) / 100;
                    setConfigLocal(await MonitorService.setScale(v));
                  }}
                />
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.languageLabel}</span>
                <select
                  class="cp-select"
                  value={g.language}
                  onChange={async (e) => {
                    setConfigLocal(await MonitorService.updateGeneralSettings({ ...g, language: e.currentTarget.value }));
                  }}
                >
                  <option value="system">{dict.themeSystem}</option>
                  <option value="zh-CN">简体中文</option>
                  <option value="en">English</option>
                </select>
              </div>
            </div>
          </>
        )}

        {tab === "behavior" && (
          <>
            <div class="cp-section">
              <div class="cp-row">
                <div class="cp-row-text">
                  <span class="cp-row-title">{dict.lockToggle}</span>
                  <span class="cp-row-desc">{dict.lockDesc}</span>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={m.locked}
                  class={`cp-switch ${m.locked ? "is-on" : ""}`}
                  onClick={async () => setConfigLocal(await MonitorService.setLocked(!m.locked))}
                />
              </div>

              <div class="cp-row">
                <div class="cp-row-text">
                  <span class="cp-row-title">{dict.pinToggle}</span>
                  <span class="cp-row-desc">{dict.pinDesc}</span>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={m.alwaysOnTop}
                  class={`cp-switch ${m.alwaysOnTop ? "is-on" : ""}`}
                  onClick={async () => setConfigLocal(await MonitorService.setAlwaysOnTop(!m.alwaysOnTop))}
                />
              </div>

              <div class="cp-row">
                <div class="cp-row-text">
                  <span class="cp-row-title">{dict.snapToggle}</span>
                  <span class="cp-row-desc">{dict.snapDesc}</span>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={m.snapToEdges}
                  class={`cp-switch ${m.snapToEdges ? "is-on" : ""}`}
                  onClick={async () =>
                    setConfigLocal(await MonitorService.setSnapToEdges(!m.snapToEdges, m.snapThreshold))
                  }
                />
              </div>

              {m.snapToEdges && (
                <div class="cp-row">
                  <div class="cp-row-text">
                    <span class="cp-row-title">{dict.snapThresholdLabel}</span>
                    <span class="cp-row-desc tabular-nums">{m.snapThreshold} px</span>
                  </div>
                  <input
                    type="range"
                    class="cp-range"
                    min="8"
                    max="48"
                    step="2"
                    value={m.snapThreshold}
                    onInput={async (e) => {
                      const px = Number(e.currentTarget.value);
                      setConfigLocal(await MonitorService.setSnapToEdges(true, px));
                    }}
                  />
                </div>
              )}

              <div class="cp-row">
                <div class="cp-row-text">
                  <span class="cp-row-title">{dict.clickThroughToggle}</span>
                  <span class="cp-row-desc">
                    {dict.clickThroughDesc.replace("{shortcut}", shortcutLabel)}
                  </span>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={m.clickThrough}
                  class={`cp-switch ${m.clickThrough ? "is-on" : ""}`}
                  onClick={async () => setConfigLocal(await MonitorService.setClickThrough(!m.clickThrough))}
                />
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.showTraySpeed}</span>
                <button
                  type="button"
                  role="switch"
                  aria-checked={g.showTraySpeed}
                  class={`cp-switch ${g.showTraySpeed ? "is-on" : ""}`}
                  onClick={async () =>
                    setConfigLocal(await MonitorService.updateGeneralSettings({ ...g, showTraySpeed: !g.showTraySpeed }))
                  }
                />
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.showInDock}</span>
                <button
                  type="button"
                  role="switch"
                  aria-checked={g.showInDock}
                  class={`cp-switch ${g.showInDock ? "is-on" : ""}`}
                  onClick={async () =>
                    setConfigLocal(await MonitorService.updateGeneralSettings({ ...g, showInDock: !g.showInDock }))
                  }
                />
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.launchAtLogin}</span>
                <button
                  type="button"
                  role="switch"
                  aria-checked={g.launchAtLogin}
                  class={`cp-switch ${g.launchAtLogin ? "is-on" : ""}`}
                  onClick={async () =>
                    setConfigLocal(await MonitorService.updateGeneralSettings({ ...g, launchAtLogin: !g.launchAtLogin }))
                  }
                />
              </div>
            </div>

            <div class="cp-section">
              <div class="cp-btn-row">
                <button type="button" class="cp-btn" onClick={async () => setConfigLocal(await MonitorService.resetMonitorPosition())}>
                  {dict.resetPosition}
                </button>
                <button
                  type="button"
                  class="cp-btn"
                  onClick={() => void (m.visible ? MonitorService.hideMonitor() : MonitorService.showMonitor())}
                >
                  {m.visible ? dict.hideMonitor : dict.showMonitor}
                </button>
                <button type="button" class="cp-btn" onClick={async () => setConfigLocal(await MonitorService.resetDefaults())}>
                  {dict.resetDefaults}
                </button>
              </div>
            </div>
          </>
        )}

        {tab === "data" && (
          <>
            <div class="cp-section">
              <h3 class="cp-section-title">{dict.connectionMode}</h3>
              <div class="cp-row">
                <select
                  class="cp-select"
                  style={{ width: "100%" }}
                  value={connMode}
                  onChange={(e) => setConnMode(e.currentTarget.value)}
                >
                  <option value="auto">{dict.connAuto}</option>
                  <option value="manual">{dict.connManual}</option>
                </select>
              </div>

              {connMode === "manual" && (
                <>
                  <div class="cp-row-text">
                    <span class="cp-row-desc">{dict.endpointLabel}</span>
                    <input
                      class="cp-input"
                      type="text"
                      value={endpoint}
                      placeholder="http://127.0.0.1:9097"
                      onInput={(e) => setEndpoint(e.currentTarget.value)}
                    />
                  </div>
                  <div class="cp-row-text">
                    <span class="cp-row-desc">{dict.secretLabel}</span>
                    <input
                      class="cp-input"
                      type="password"
                      value={secret}
                      placeholder="••••••••"
                      onInput={(e) => setSecret(e.currentTarget.value)}
                    />
                  </div>
                </>
              )}

              <div class="cp-btn-row">
                <button type="button" class="cp-btn cp-btn--primary" onClick={() => void handleSaveConn()}>
                  {dict.saveReconnect}
                </button>
                {connMode === "manual" && (
                  <button type="button" class="cp-btn" disabled={testing} onClick={() => void handleTestConn()}>
                    {dict.testConnection}
                  </button>
                )}
              </div>
              {testMsg && <span class="cp-row-desc">{testMsg}</span>}
            </div>

            <div class="cp-section">
              <div class="cp-row">
                <span class="cp-row-title">{dict.proxyGroupLabel}</span>
                <select
                  class="cp-select"
                  value={m.selectedProxyGroup}
                  onChange={async (e) => setConfigLocal(await MonitorService.setProxyGroup(e.currentTarget.value))}
                >
                  <option value="auto">{dict.autoOption}</option>
                  {groups.map((grp) => (
                    <option key={grp} value={grp}>{grp}</option>
                  ))}
                </select>
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.subscriptionLabel}</span>
                <select
                  class="cp-select"
                  value={m.selectedSubscription}
                  onChange={async (e) => setConfigLocal(await MonitorService.setSubscription(e.currentTarget.value))}
                >
                  <option value="auto">{dict.autoOption}</option>
                  {subs.map((sub) => (
                    <option key={sub.id || sub.name} value={sub.id || sub.name}>{sub.name}</option>
                  ))}
                </select>
              </div>

              <div class="cp-row">
                <div class="cp-row-text">
                  <span class="cp-row-title">{dict.showRemainingQuota}</span>
                  <span class="cp-row-desc">{dict.showRemainingQuotaDesc}</span>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={m.fields.showRemainingQuota}
                  class={`cp-switch ${m.fields.showRemainingQuota ? "is-on" : ""}`}
                  onClick={() => void updateMonitorField("showRemainingQuota", !m.fields.showRemainingQuota)}
                />
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.refreshInterval}</span>
                <select
                  class="cp-select"
                  value={m.refreshInterval}
                  onChange={async (e) => {
                    const next = { ...m, refreshInterval: Number(e.currentTarget.value) };
                    setConfigLocal(await MonitorService.updateMonitorSettings(next));
                  }}
                >
                  <option value={500}>500 ms</option>
                  <option value={1000}>1000 ms</option>
                  <option value={2000}>2000 ms</option>
                  <option value={3000}>3000 ms</option>
                </select>
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.chartHistory}</span>
                <select
                  class="cp-select"
                  value={m.chartHistorySeconds}
                  onChange={async (e) => {
                    const next = { ...m, chartHistorySeconds: Number(e.currentTarget.value) };
                    setConfigLocal(await MonitorService.updateMonitorSettings(next));
                  }}
                >
                  <option value={30}>30 s</option>
                  <option value={60}>60 s</option>
                  <option value={120}>120 s</option>
                </select>
              </div>
            </div>

            <div class="cp-section">
              <h3 class="cp-section-title">{dict.visibleFields}</h3>
              <div class="cp-field-grid">
                {(
                  [
                    ["showLatency", dict.latency],
                    ["showSubscription", dict.subscription],
                    ["showRuntimeBadges", `${dict.sysProxy} / ${dict.tun}`],
                    ["showConnections", dict.activeConnections],
                    ["showMemory", dict.coreMemory],
                    ["showTotals", `${dict.sessionDownload} / ${dict.sessionUpload}`],
                    ["showExpiry", dict.subExpiry],
                  ] as [keyof MonitorFields, string][]
                ).map(([k, label]) => (
                  <label key={k} class="cp-check-item">
                    <input
                      type="checkbox"
                      checked={m.fields[k]}
                      onChange={(e) => void updateMonitorField(k, e.currentTarget.checked)}
                    />
                    <span>{label}</span>
                  </label>
                ))}
              </div>
            </div>
          </>
        )}

        {tab === "about" && (
          <>
            <div class="cp-section">
              <div class="cp-brand" style={{ gap: "10px" }}>
                <BrandIcon size={34} />
                <div class="cp-row-text">
                  <span class="cp-row-title" style={{ fontSize: "15px" }}>
                    Clash Prism v{systemInfo?.version || "0.1.0"}
                  </span>
                  <span class="cp-row-desc">{dict.aboutSubtitle}</span>
                </div>
              </div>

              <div class="cp-row-text">
                <span class="cp-row-desc">{dict.dataDirLabel}</span>
                <div class="cp-mono-box">{systemInfo?.dataDir || "—"}</div>
              </div>

              <div class="cp-row-text">
                <span class="cp-row-desc">{dict.licenseLabel}</span>
                <span class="cp-row-desc" style={{ lineHeight: 1.55 }}>
                  {dict.licenseNotice}
                </span>
              </div>
            </div>

            <div class="cp-section">
              <div class="cp-row">
                <div class="cp-row-text">
                  <span class="cp-section-title">{dict.autoUpdateLabel}</span>
                  <span class="cp-row-desc">
                    {dict.updateSignedBadge} · {updateStatus?.repo || "Lonstarcat/Clash-Prism"} · {dict.updateChannelPublic}
                  </span>
                </div>
                <button
                  type="button"
                  class="cp-btn cp-btn--primary"
                  onClick={() => void UpdateService.checkForUpdates()}
                >
                  {dict.checkForUpdates}
                </button>
              </div>

              {updateStatus?.availableVersion && (
                <span class="cp-row-title" style={{ color: "var(--cp-accent-primary)", fontSize: "12px" }}>
                  {dict.updateAvailableBadge.replace("{ver}", updateStatus.availableVersion)}
                </span>
              )}

              {updateStatus && !updateStatus.enabled && (
                <span class="cp-row-desc">{dict.updateDevNotice}</span>
              )}

              <div class="cp-row">
                <span class="cp-row-title">{dict.updateAutoCheck}</span>
                <button
                  type="button"
                  role="switch"
                  aria-checked={config.updates.autoCheck}
                  class={`cp-switch ${config.updates.autoCheck ? "is-on" : ""}`}
                  onClick={() => void handleSaveUpdates({ autoCheck: !config.updates.autoCheck })}
                />
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.updateAutoDownload}</span>
                <button
                  type="button"
                  role="switch"
                  aria-checked={config.updates.autoDownload}
                  class={`cp-switch ${config.updates.autoDownload ? "is-on" : ""}`}
                  onClick={() => void handleSaveUpdates({ autoDownload: !config.updates.autoDownload })}
                />
              </div>

              <div class="cp-row">
                <span class="cp-row-title">{dict.updatePrereleases}</span>
                <button
                  type="button"
                  role="switch"
                  aria-checked={config.updates.includePrereleases}
                  class={`cp-switch ${config.updates.includePrereleases ? "is-on" : ""}`}
                  onClick={() =>
                    void handleSaveUpdates({ includePrereleases: !config.updates.includePrereleases })
                  }
                />
              </div>
            </div>
          </>
        )}
      </div>

      {needsControllerGuide && !guideDismissed && (
        <ControllerGuideModal
          status={snapshot.status}
          errorMessage={snapshot.errorMessage}
          reconnecting={reconnecting}
          dict={dict}
          onReconnect={() => {
            setReconnecting(true);
            if (reconnectTimerRef.current !== null) {
              window.clearTimeout(reconnectTimerRef.current);
            }
            reconnectTimerRef.current = window.setTimeout(() => {
              setReconnecting(false);
              reconnectTimerRef.current = null;
            }, 3500);
            void ConnectionService.reconnect();
          }}
          onCheckSecret={() => {
            setTab("data");
            setReconnecting(false);
            setGuideDismissed(true);
          }}
          onDismiss={() => {
            setReconnecting(false);
            setGuideDismissed(true);
          }}
        />
      )}
    </div>
  );
}
