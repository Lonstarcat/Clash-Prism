import { useCallback, useEffect, useState } from "preact/hooks";
import {
  DashboardService,
  MonitorService,
  type AccessLogRow,
  type LiveConnectionRow,
  type OverviewStats,
  type TrafficRankRow,
} from "../mygo";
import { useAppState } from "../hooks/useAppState";
import { formatProxyModeLabel } from "../i18n";
import {
  BrandIcon,
  IconActivity,
  IconCreditCard,
  IconDashboard,
  IconDownload,
  IconFileText,
  IconGlobe,
  IconLayers,
  IconMonitor,
  IconRefresh,
  IconServer,
  IconSettings,
} from "../components/Icons";
import { SubscriptionProgress } from "../components/SubscriptionProgress";
import { formatBytes, formatQuotaPair, formatShortTime, formatSpeed } from "../utils/format";
import "./dashboard.css";

type NavSection = "overview" | "apps" | "domains" | "nodes" | "subscriptions" | "live" | "records";
type RangeKey = "24h" | "7d" | "30d" | "all";

export function DashboardApp() {
  const { config, snapshot, dict, isPreview } = useAppState();
  const [section, setSection] = useState<NavSection>("overview");
  const [timeRange, setTimeRange] = useState<RangeKey>("24h");
  const [proxyOnly, setProxyOnly] = useState<boolean>(false);
  const [search, setSearch] = useState<string>("");

  const [overview, setOverview] = useState<OverviewStats | null>(null);
  const [rows, setRows] = useState<TrafficRankRow[]>([]);
  const [liveConns, setLiveConns] = useState<LiveConnectionRow[]>([]);
  const [accessLog, setAccessLog] = useState<AccessLogRow[]>([]);

  const loadData = useCallback(async () => {
    if (isPreview) return;
    try {
      if (section === "overview") {
        const [ov, topApps] = await Promise.all([
          DashboardService.getOverview(timeRange, proxyOnly),
          DashboardService.getBreakdown("app", timeRange, proxyOnly, ""),
        ]);
        setOverview(ov);
        setRows(topApps.slice(0, 8));
      } else if (section === "apps" || section === "domains" || section === "nodes" || section === "subscriptions") {
        const dim = section === "apps" ? "app" : section === "domains" ? "domain" : section === "nodes" ? "node" : "subscription";
        const data = await DashboardService.getBreakdown(dim, timeRange, proxyOnly, search);
        setRows(data);
      } else if (section === "live") {
        setLiveConns(await DashboardService.getLiveConnections());
      } else if (section === "records") {
        setAccessLog(await DashboardService.getAccessLog(search, proxyOnly, 200));
      }
    } catch {
      // Non-fatal UI refresh error
    }
  }, [section, timeRange, proxyOnly, search, isPreview]);

  useEffect(() => {
    void loadData();
    const ms = section === "live" ? 2000 : 6000;
    const id = window.setInterval(() => void loadData(), ms);
    return () => window.clearInterval(id);
  }, [loadData, section]);

  const handleExportCSV = async () => {
    if (isPreview) return;
    const csvText = await DashboardService.exportCSV(timeRange, proxyOnly);
    const blob = new Blob([csvText], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `clash-prism-traffic-${timeRange}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const downRate = formatSpeed(snapshot?.downSpeed || 0);
  const upRate = formatSpeed(snapshot?.upSpeed || 0);
  const subs = snapshot?.availableSubscriptions || [];

  const navItems: { key: NavSection; label: string; icon: preact.JSX.Element }[] = [
    { key: "overview", label: dict.dashOverview, icon: <IconDashboard /> },
    { key: "apps", label: dict.dashApps, icon: <IconLayers /> },
    { key: "domains", label: dict.dashDomains, icon: <IconGlobe /> },
    { key: "nodes", label: dict.dashNodes, icon: <IconServer /> },
    { key: "subscriptions", label: dict.dashSubscriptions, icon: <IconCreditCard /> },
    { key: "live", label: dict.dashLive, icon: <IconActivity /> },
    { key: "records", label: dict.dashRecords, icon: <IconFileText /> },
  ];

  const rangeLabel = (rk: RangeKey): string => {
    switch (rk) {
      case "24h":
        return dict.range24h;
      case "7d":
        return dict.range7d;
      case "30d":
        return dict.range30d;
      default:
        return dict.rangeAll;
    }
  };

  const maxRowTotal = rows.reduce((acc, r) => Math.max(acc, r.total), 1);

  return (
    <div class="cp-dash-root">
      <aside class="cp-dash-sidebar">
        <div>
          <div class="cp-brand" style={{ padding: "2px 6px" }}>
            <BrandIcon size={24} />
            <span class="cp-brand-title" style={{ fontSize: "14.5px" }}>{dict.appName}</span>
          </div>

          <nav class="cp-dash-nav">
            {navItems.map((it) => (
              <button
                key={it.key}
                type="button"
                class={`cp-nav-item ${section === it.key ? "is-active" : ""}`}
                onClick={() => setSection(it.key)}
              >
                {it.icon}
                <span>{it.label}</span>
              </button>
            ))}
          </nav>
        </div>

        <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
          <div class="cp-dash-foot-status">
            <div style={{ display: "flex", alignItems: "center", gap: "6px" }}>
              <span class={`cp-dot cp-dot--${snapshot?.status || "disconnected"}`} />
              <span style={{ fontWeight: 500, color: "var(--cp-text-primary)" }}>
                {snapshot?.proxy.resolvedNode || dict.statusDisconnected}
              </span>
            </div>
            <div class="tabular-nums" style={{ display: "flex", justifyContent: "space-between", fontSize: "11px" }}>
              <span style={{ color: "var(--cp-traffic-down)" }}>↓ {downRate.full}</span>
              <span style={{ color: "var(--cp-traffic-up)" }}>↑ {upRate.full}</span>
            </div>
          </div>

          <div style={{ display: "flex", gap: "6px" }}>
            <button
              type="button"
              class="cp-btn"
              style={{ flex: 1, fontSize: "11.5px", padding: "6px 8px" }}
              onClick={() => {
                if (isPreview) return;
                void (config?.monitor.visible ? MonitorService.hideMonitor() : MonitorService.showMonitor());
              }}
            >
              <IconMonitor size={13} />
              <span>{config?.monitor.visible ? dict.hideMonitor : dict.showMonitor}</span>
            </button>
            <button
              type="button"
              class="cp-btn"
              style={{ padding: "6px 8px" }}
              title={dict.openSettings}
              aria-label={dict.openSettings}
              onClick={() => {
                if (!isPreview) void MonitorService.openSettings();
              }}
            >
              <IconSettings size={14} />
            </button>
          </div>
        </div>
      </aside>

      <main class="cp-dash-main">
        <header class="cp-dash-toolbar">
          <div class="cp-dash-toolbar-group">
            <div class="cp-seg">
              {(["24h", "7d", "30d", "all"] as RangeKey[]).map((rk) => (
                <button
                  key={rk}
                  type="button"
                  class={`cp-seg-btn ${timeRange === rk ? "is-active" : ""}`}
                  onClick={() => setTimeRange(rk)}
                >
                  {rangeLabel(rk)}
                </button>
              ))}
            </div>

            <div class="cp-seg">
              <button
                type="button"
                class={`cp-seg-btn ${!proxyOnly ? "is-active" : ""}`}
                onClick={() => setProxyOnly(false)}
              >
                {dict.allTraffic}
              </button>
              <button
                type="button"
                class={`cp-seg-btn ${proxyOnly ? "is-active" : ""}`}
                onClick={() => setProxyOnly(true)}
              >
                {dict.proxyOnly}
              </button>
            </div>
          </div>

          <div class="cp-dash-toolbar-group">
            {(section === "apps" || section === "domains" || section === "nodes" || section === "records") && (
              <input
                type="search"
                class="cp-input"
                style={{ width: "200px", padding: "5px 9px" }}
                placeholder={dict.searchPlaceholder}
                value={search}
                onInput={(e) => setSearch(e.currentTarget.value)}
              />
            )}
            <button
              type="button"
              class="cp-btn"
              onClick={() => void loadData()}
              title={dict.refresh}
              aria-label={dict.refresh}
            >
              <IconRefresh size={13} />
            </button>
            <button type="button" class="cp-btn" onClick={() => void handleExportCSV()}>
              <IconDownload size={13} />
              <span>{dict.exportCSV}</span>
            </button>
          </div>
        </header>

        <div class="cp-dash-scroll">
          {section === "overview" && (
            <>
              <div class="cp-kpi-grid">
                <div class="cp-kpi-card">
                  <span class="cp-kpi-label">{dict.download} ({rangeLabel(timeRange)})</span>
                  <span class="cp-kpi-val tabular-nums" style={{ color: "var(--cp-traffic-down)" }}>
                    {formatBytes(overview?.totalDownload ?? 0)}
                  </span>
                  <span class="cp-kpi-sub tabular-nums">
                    {dict.proxyOnly}: {formatBytes(overview?.proxyDownload ?? 0)}
                  </span>
                </div>
                <div class="cp-kpi-card">
                  <span class="cp-kpi-label">{dict.upload} ({rangeLabel(timeRange)})</span>
                  <span class="cp-kpi-val tabular-nums" style={{ color: "var(--cp-traffic-up)" }}>
                    {formatBytes(overview?.totalUpload ?? 0)}
                  </span>
                  <span class="cp-kpi-sub tabular-nums">
                    {dict.proxyOnly}: {formatBytes(overview?.proxyUpload ?? 0)}
                  </span>
                </div>
                <div class="cp-kpi-card">
                  <span class="cp-kpi-label">{dict.activeConnections}</span>
                  <span class="cp-kpi-val tabular-nums">{snapshot?.activeConnections ?? 0}</span>
                  <span class="cp-kpi-sub tabular-nums">
                    {dict.appsAndDomains
                      .replace("{apps}", String(overview?.uniqueApps ?? 0))
                      .replace("{domains}", String(overview?.uniqueDomains ?? 0))}
                  </span>
                </div>
                <div class="cp-kpi-card">
                  <span class="cp-kpi-label">{dict.coreMemory}</span>
                  <span class="cp-kpi-val tabular-nums">
                    {snapshot && snapshot.memoryBytes > 0 ? formatBytes(snapshot.memoryBytes) : "—"}
                  </span>
                  <span class="cp-kpi-sub">
                    {snapshot?.coreVersion || "Mihomo"} · {formatProxyModeLabel(snapshot?.proxyMode, dict)}
                  </span>
                </div>
              </div>

              <div class="cp-panel">
                <div class="cp-panel-head">
                  <h3 class="cp-panel-title">{dict.dashOverview}</h3>
                  <span class="cp-kpi-sub">
                    {dict.bucketsCount.replace("{count}", String(overview?.series.length || 0))}
                  </span>
                </div>
                {overview && overview.series.length > 0 ? (
                  <svg class="cp-bar-chart" viewBox="0 0 600 140" preserveAspectRatio="none">
                    {(() => {
                      const series = overview.series;
                      const maxB = series.reduce((m, b) => Math.max(m, b.download + b.upload), 1);
                      const barW = Math.max(4, Math.min(24, 580 / series.length - 3));
                      const step = 580 / series.length;
                      return series.map((b, i) => {
                        const x = 10 + i * step;
                        const totalH = ((b.download + b.upload) / maxB) * 120;
                        const downH = (b.download / maxB) * 120;
                        const upH = Math.max(0, totalH - downH);
                        return (
                          <g key={b.ts}>
                            <rect
                              x={x}
                              y={130 - downH}
                              width={barW}
                              height={Math.max(1, downH)}
                              rx="2"
                              fill="var(--cp-traffic-down)"
                              opacity="0.85"
                            />
                            {upH > 0.5 && (
                              <rect
                                x={x}
                                y={130 - downH - upH}
                                width={barW}
                                height={upH}
                                rx="2"
                                fill="var(--cp-traffic-up)"
                                opacity="0.85"
                              />
                            )}
                          </g>
                        );
                      });
                    })()}
                  </svg>
                ) : (
                  <div class="cp-empty">{dict.noData}</div>
                )}
              </div>

              <div class="cp-panel">
                <div class="cp-panel-head">
                  <h3 class="cp-panel-title">{dict.dashApps}</h3>
                </div>
                {rows.length === 0 ? (
                  <div class="cp-empty">{dict.noData}</div>
                ) : (
                  <table class="cp-table">
                    <thead>
                      <tr>
                        <th>{dict.colName}</th>
                        <th style={{ width: "30%" }}>{dict.colShare}</th>
                        <th class="is-num">{dict.colDownload}</th>
                        <th class="is-num">{dict.colUpload}</th>
                        <th class="is-num">{dict.colTotal}</th>
                      </tr>
                    </thead>
                    <tbody>
                      {rows.map((r) => (
                        <tr key={r.name}>
                          <td class="is-primary">{r.name}</td>
                          <td>
                            <SubscriptionProgress percent={(r.total / maxRowTotal) * 100} height={5} />
                          </td>
                          <td class="is-num tabular-nums">{formatBytes(r.download)}</td>
                          <td class="is-num tabular-nums">{formatBytes(r.upload)}</td>
                          <td class="is-num tabular-nums" style={{ fontWeight: 600 }}>{formatBytes(r.total)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}
              </div>
            </>
          )}

          {(section === "apps" || section === "domains" || section === "nodes") && (
            <div class="cp-panel">
              {rows.length === 0 ? (
                <div class="cp-empty">{dict.noData}</div>
              ) : (
                <table class="cp-table">
                  <thead>
                    <tr>
                      <th>{dict.colName}</th>
                      <th style={{ width: "26%" }}>{dict.colShare}</th>
                      <th class="is-num">{dict.colDownload}</th>
                      <th class="is-num">{dict.colUpload}</th>
                      <th class="is-num">{dict.colTotal}</th>
                      <th class="is-num">{dict.colConns}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map((r) => (
                      <tr key={r.name}>
                        <td class="is-primary" title={r.name}>{r.name}</td>
                        <td>
                          <SubscriptionProgress percent={(r.total / maxRowTotal) * 100} height={5} />
                        </td>
                        <td class="is-num tabular-nums">{formatBytes(r.download)}</td>
                        <td class="is-num tabular-nums">{formatBytes(r.upload)}</td>
                        <td class="is-num tabular-nums" style={{ fontWeight: 600 }}>{formatBytes(r.total)}</td>
                        <td class="is-num tabular-nums">{r.connections}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </div>
          )}

          {section === "subscriptions" && (
            <>
              <div class="cp-panel">
                <h3 class="cp-panel-title">{dict.providerQuotaTitle}</h3>
                {subs.length === 0 ? (
                  <div class="cp-empty">{dict.subUnknown}</div>
                ) : (
                  <div class="cp-sub-grid">
                    {subs.map((sub) => (
                      <div key={sub.id || sub.name} class="cp-kpi-card" style={{ gap: "8px" }}>
                        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline" }}>
                          <span style={{ fontWeight: 600, fontSize: "13.5px" }}>{sub.name}</span>
                          <span class="tabular-nums" style={{ fontSize: "12px", color: "var(--cp-text-muted)" }}>
                            {sub.usagePercent >= 0 ? `${sub.usagePercent.toFixed(1)}%` : sub.isUnlimited ? dict.subUnlimited : "—"}
                          </span>
                        </div>
                        <SubscriptionProgress percent={sub.usagePercent} overQuota={sub.overQuota} height={5} />
                        <div class="tabular-nums" style={{ display: "flex", justifyContent: "space-between", fontSize: "11.5px", color: "var(--cp-text-muted)" }}>
                          <span>{sub.hasQuota && sub.total > 0 ? formatQuotaPair(sub.used, sub.total) : dict.subNoQuota}</span>
                          <span>{sub.hasExpiry ? sub.expireDate : "—"}</span>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              <div class="cp-panel">
                <h3 class="cp-panel-title">{dict.localCountTitle}</h3>
                {rows.length === 0 ? (
                  <div class="cp-empty">{dict.noData}</div>
                ) : (
                  <table class="cp-table">
                    <thead>
                      <tr>
                        <th>{dict.colName}</th>
                        <th class="is-num">{dict.colDownload}</th>
                        <th class="is-num">{dict.colUpload}</th>
                        <th class="is-num">{dict.colTotal}</th>
                        <th class="is-num">{dict.colConns}</th>
                      </tr>
                    </thead>
                    <tbody>
                      {rows.map((r) => (
                        <tr key={r.name}>
                          <td class="is-primary">{r.name}</td>
                          <td class="is-num tabular-nums">{formatBytes(r.download)}</td>
                          <td class="is-num tabular-nums">{formatBytes(r.upload)}</td>
                          <td class="is-num tabular-nums" style={{ fontWeight: 600 }}>{formatBytes(r.total)}</td>
                          <td class="is-num tabular-nums">{r.connections}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}
              </div>
            </>
          )}

          {section === "live" && (
            <div class="cp-panel">
              {liveConns.length === 0 ? (
                <div class="cp-empty">{dict.noData}</div>
              ) : (
                <table class="cp-table">
                  <thead>
                    <tr>
                      <th>{dict.colApp}</th>
                      <th>{dict.colHost}</th>
                      <th>{dict.colNode}</th>
                      <th>{dict.colRule}</th>
                      <th class="is-num">{dict.colDownload}</th>
                      <th class="is-num">{dict.colUpload}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {liveConns.slice(0, 150).map((c) => (
                      <tr key={c.id}>
                        <td class="is-primary">{c.appName}</td>
                        <td class="is-primary" title={c.host}>{c.host}</td>
                        <td>{c.chains?.[0] || "DIRECT"}</td>
                        <td style={{ color: "var(--cp-text-muted)" }}>{c.rule}</td>
                        <td class="is-num tabular-nums">{formatBytes(c.download)}</td>
                        <td class="is-num tabular-nums">{formatBytes(c.upload)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </div>
          )}

          {section === "records" && (
            <div class="cp-panel">
              {accessLog.length === 0 ? (
                <div class="cp-empty">{dict.noData}</div>
              ) : (
                <table class="cp-table">
                  <thead>
                    <tr>
                      <th>{dict.colTime}</th>
                      <th>{dict.colApp}</th>
                      <th>{dict.colHost}</th>
                      <th>{dict.colNode}</th>
                      <th>{dict.colRule}</th>
                      <th class="is-num">{dict.colDownload}</th>
                      <th class="is-num">{dict.colUpload}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {accessLog.map((r) => (
                      <tr key={r.id}>
                        <td class="tabular-nums">{formatShortTime(r.ts)}</td>
                        <td class="is-primary">{r.appName}</td>
                        <td class="is-primary" title={r.host}>{r.host}</td>
                        <td>{r.node}</td>
                        <td style={{ color: "var(--cp-text-muted)" }}>{r.rule}</td>
                        <td class="is-num tabular-nums">{formatBytes(r.download)}</td>
                        <td class="is-num tabular-nums">{formatBytes(r.upload)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </div>
          )}
        </div>
      </main>
    </div>
  );
}
