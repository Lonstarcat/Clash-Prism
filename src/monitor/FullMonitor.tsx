import type { AppConfig, MonitorSnapshot } from "../mygo";
import { formatGroupTypeLabel, formatProxyModeLabel, type Dict } from "../i18n";
import { BrandIcon, IconArrowDown, IconArrowUp } from "../components/Icons";
import { WindowControls } from "../components/WindowControls";
import { SubscriptionProgress } from "../components/SubscriptionProgress";
import { TrafficChart } from "../components/TrafficChart";
import {
  formatBytes,
  formatLatency,
  formatQuotaPair,
  formatSpeed,
  latencyTone,
} from "../utils/format";

interface FullModeProps {
  config: AppConfig;
  snapshot: MonitorSnapshot;
  dict: Dict;
  windowVisible: boolean;
  modeActive?: boolean;
  settingsOpen?: boolean;
  onCycleMode: () => void;
  onToggleLock: () => void;
  onTogglePin: () => void;
  onOpenSettings: () => void;
}

function statusText(status: MonitorSnapshot["status"], dict: Dict): string {
  switch (status) {
    case "running": return dict.statusRunning;
    case "connecting": return dict.statusConnecting;
    case "reconnecting": return dict.statusReconnecting;
    case "unauthorized": return dict.statusUnauthorized;
    case "stale": return dict.statusStale;
    case "unsupported": return dict.statusUnsupported;
    default: return dict.statusDisconnected;
  }
}

export function FullMonitor({
  config,
  snapshot,
  dict,
  windowVisible,
  modeActive = false,
  settingsOpen = false,
  onCycleMode,
  onToggleLock,
  onTogglePin,
  onOpenSettings,
}: FullModeProps) {
  const down = formatSpeed(snapshot.downSpeed);
  const up = formatSpeed(snapshot.upSpeed);
  const proxy = snapshot.proxy;
  const sub = snapshot.subscription;
  const fields = config.monitor.fields;

  const nodeName = proxy.resolvedNode || "—";
  const groupLabel = proxy.selectedGroup || "—";
  const latStr = formatLatency(proxy.latencyMs, proxy.latencyAvailable);
  const latCls = latencyTone(proxy.latencyMs, proxy.latencyAvailable);

  const subSubtitleParts: string[] = [];
  if (groupLabel !== "—") subSubtitleParts.push(groupLabel);
  if (proxy.groupType) subSubtitleParts.push(formatGroupTypeLabel(proxy.groupType, dict));
  if (proxy.isDynamic) subSubtitleParts.push(dict.dynamicRouting);
  const proxySubLine = subSubtitleParts.join(" · ") || snapshot.coreVersion || "Mihomo";

  const modeBadge = formatProxyModeLabel(snapshot.proxyMode, dict);
  const isRunning = snapshot.status === "running";
  const hasMode = isRunning && Boolean(snapshot.proxyMode) && snapshot.proxyMode.toLowerCase() !== "unknown";
  const historySec = config.monitor.chartHistorySeconds || 60;

  const showRemaining = Boolean(fields.showRemainingQuota);
  const remPercent = sub.usagePercent >= 0 ? Math.max(0, Math.round((100 - sub.usagePercent) * 10) / 10) : -1;
  const barPercent = showRemaining ? remPercent : sub.usagePercent;

  // Single authoritative subscription quota summary (zero duplicate display)
  let quotaSummary = "—";
  if (sub.available) {
    if (sub.isUnlimited) {
      quotaSummary = dict.subUnlimited;
    } else if (!sub.hasQuota) {
      quotaSummary = dict.subNoQuota;
    } else if (showRemaining) {
      const remStr = sub.remaining >= 0 ? formatBytes(sub.remaining) : "—";
      const pctStr = remPercent >= 0 ? ` · ${remPercent.toFixed(1)}%` : "";
      quotaSummary = `${dict.subRemainingShort} ${remStr}${pctStr}`;
    } else if (sub.total > 0) {
      const pctStr = sub.usagePercent >= 0 ? ` · ${sub.usagePercent.toFixed(1)}%` : "";
      quotaSummary = `${formatQuotaPair(sub.used, sub.total)}${pctStr}`;
    } else {
      quotaSummary = formatBytes(sub.used);
    }
  }

  return (
    <>
      <div class="cp-header">
        <div class="cp-brand">
          <BrandIcon size={18} />
          <span class="cp-brand-title">{dict.appName}</span>
          {snapshot.stale && <span class="cp-stale-pill">{dict.statusStale}</span>}
        </div>
        <WindowControls
          mode={config.monitor.mode}
          modeActive={modeActive}
          locked={config.monitor.locked}
          alwaysOnTop={config.monitor.alwaysOnTop}
          settingsOpen={settingsOpen}
          dict={dict}
          onCycleMode={onCycleMode}
          onToggleLock={onToggleLock}
          onTogglePin={onTogglePin}
          onOpenSettings={onOpenSettings}
        />
      </div>

      <div class="cp-full-body">
        {/* Section 1: Compact Borderless Proxy Strip */}
        <div class="cp-full-proxy">
          <div class="cp-proxy-main">
            <span class="cp-full-proxy-left">
              <span class={`cp-dot cp-dot--${snapshot.status}`} title={snapshot.errorMessage || snapshot.status} />
              <span class="cp-proxy-name" title={proxy.chain?.join(" → ") || nodeName}>
                {nodeName}
              </span>
            </span>
            {fields.showLatency && (
              <span class={`cp-proxy-lat tabular-nums cp-lat--${latCls}`}>
                {latStr}
              </span>
            )}
          </div>
          <div class="cp-proxy-sub" title={proxySubLine}>
            {proxySubLine}
          </div>
        </div>

        {/* Section 2: Hero Traffic Stage (Speeds + Curve + Axis with subtle top highlight & reserved height) */}
        <div class="cp-full-traffic">
          <div class="cp-full-speeds">
            <div class="cp-full-speed-col">
              <span class="cp-speed-head">
                <IconArrowDown size={11} />
                <span>{dict.downloadCaps}</span>
              </span>
              <div class="cp-speed-val-row cp-speed--down tabular-nums">
                <span class="cp-full-speed-num">{down.value}</span>
                <span class="cp-speed-unit">{down.unit}</span>
              </div>
            </div>
            <div class="cp-full-speed-col">
              <span class="cp-speed-head">
                <IconArrowUp size={11} />
                <span>{dict.uploadCaps}</span>
              </span>
              <div class="cp-speed-val-row cp-speed--up tabular-nums">
                <span class="cp-full-speed-num">{up.value}</span>
                <span class="cp-speed-unit">{up.unit}</span>
              </div>
            </div>
          </div>

          <TrafficChart
            history={snapshot.history}
            windowSeconds={historySec}
            paused={!windowVisible}
            height={76}
            ariaLabel={dict.chartAriaLabel}
          />
          <div class="cp-chart-axis tabular-nums">
            <span>{dict.chartAgo.replace("{sec}", String(historySec))}</span>
            <span>{dict.chartNow}</span>
          </div>
        </div>

        {/* Section 3: Compact 2-Row Secondary Metrics (no heavy card boxes) */}
        {(fields.showConnections || fields.showMemory || fields.showTotals) && (
          <div class="cp-full-metrics">
            {fields.showConnections && (
              <div class="cp-metric-pair">
                <span class="cp-metric-label">{dict.activeConnections}</span>
                <span class="cp-metric-val tabular-nums">{snapshot.activeConnections}</span>
              </div>
            )}
            {fields.showMemory && (
              <div class="cp-metric-pair">
                <span class="cp-metric-label">{dict.coreMemory}</span>
                <span class="cp-metric-val tabular-nums">
                  {snapshot.memoryBytes > 0 ? formatBytes(snapshot.memoryBytes) : "—"}
                </span>
              </div>
            )}
            {fields.showTotals && (
              <>
                <div class="cp-metric-pair" title={dict.scopeCore}>
                  <span class="cp-metric-label">{dict.sessionDownload}</span>
                  <span class="cp-metric-val tabular-nums">{formatBytes(snapshot.sessionDownload)}</span>
                </div>
                <div class="cp-metric-pair" title={dict.scopeCore}>
                  <span class="cp-metric-label">{dict.sessionUpload}</span>
                  <span class="cp-metric-val tabular-nums">{formatBytes(snapshot.sessionUpload)}</span>
                </div>
              </>
            )}
          </div>
        )}

        {/* Section 4: Deduplicated Borderless Subscription Strip */}
        {fields.showSubscription && (
          <div class="cp-full-sub">
            <div class="cp-sub-head">
              <span class="cp-kv-label" title={sub.name || dict.subscription}>
                {sub.available ? sub.name || dict.subscription : dict.subUnknown}
              </span>
              <span class="cp-sub-rem tabular-nums">{quotaSummary}</span>
            </div>

            <SubscriptionProgress percent={barPercent} overQuota={!showRemaining && sub.overQuota} height={5} />

            {fields.showExpiry && (
              <div class="cp-sub-meta tabular-nums">
                <span>{dict.subExpiry}</span>
                <span>
                  {!sub.hasExpiry ? (
                    "—"
                  ) : sub.isExpired ? (
                    <span class="cp-expired-tag">{sub.expireDate} ({dict.subExpired})</span>
                  ) : (
                    `${sub.expireDate} (${dict.subDaysLeft.replace("{days}", String(sub.daysRemaining))})`
                  )}
                </span>
              </div>
            )}
          </div>
        )}

        {/* Section 5: Runtime Status Footer */}
        {fields.showRuntimeBadges && (
          <div class="cp-full-footer">
            <span
              class={isRunning ? "cp-status-pill cp-status-pill--success" : "cp-status-off"}
              title={snapshot.errorMessage || snapshot.endpoint}
            >
              <span class={`cp-dot cp-dot--${snapshot.status}`} />
              <span>{statusText(snapshot.status, dict)}</span>
            </span>
            <span class="cp-footer-badges">
              <span class={snapshot.tunState === "on" ? "cp-status-pill cp-status-pill--success" : "cp-status-off"}>
                {dict.tun}
              </span>
              <span class={snapshot.systemProxyState === "on" ? "cp-status-pill cp-status-pill--success" : "cp-status-off"}>
                {dict.sysProxy}
              </span>
              <span class={hasMode ? "cp-status-pill cp-status-pill--mode" : "cp-status-off"}>
                {hasMode ? modeBadge : "—"}
              </span>
            </span>
          </div>
        )}
      </div>
    </>
  );
}
