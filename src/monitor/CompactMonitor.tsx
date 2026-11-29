import type { AppConfig, MonitorSnapshot } from "../mygo";
import { formatProxyModeLabel, type Dict } from "../i18n";
import { BrandIcon, IconArrowDown, IconArrowUp } from "../components/Icons";
import { WindowControls } from "../components/WindowControls";
import { SubscriptionProgress } from "../components/SubscriptionProgress";
import { formatBytes, formatLatency, formatQuotaPair, formatSpeed, latencyTone } from "../utils/format";

interface ModeProps {
  config: AppConfig;
  snapshot: MonitorSnapshot;
  dict: Dict;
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

export function CompactMonitor({
  config,
  snapshot,
  dict,
  modeActive = false,
  settingsOpen = false,
  onCycleMode,
  onToggleLock,
  onTogglePin,
  onOpenSettings,
}: ModeProps) {
  const down = formatSpeed(snapshot.downSpeed);
  const up = formatSpeed(snapshot.upSpeed);
  const nodeName = snapshot.proxy.resolvedNode || "—";
  const latStr = formatLatency(snapshot.proxy.latencyMs, snapshot.proxy.latencyAvailable);
  const latCls = latencyTone(snapshot.proxy.latencyMs, snapshot.proxy.latencyAvailable);
  const sub = snapshot.subscription;
  const fields = config.monitor.fields;

  const showRemaining = Boolean(fields.showRemainingQuota);
  const remPercent = sub.usagePercent >= 0 ? Math.max(0, Math.round((100 - sub.usagePercent) * 10) / 10) : -1;
  const barPercent = showRemaining ? remPercent : sub.usagePercent;

  let subRight = dict.subNoQuota;
  if (!sub.available) {
    subRight = dict.subUnknown;
  } else if (sub.isUnlimited) {
    subRight = dict.subUnlimited;
  } else if (sub.hasQuota && sub.total > 0) {
    if (showRemaining) {
      subRight = `${dict.subRemainingShort} ${formatBytes(sub.remaining)}${remPercent >= 0 ? ` · ${remPercent.toFixed(1)}%` : ""}`;
    } else {
      subRight = `${formatQuotaPair(sub.used, sub.total)}${sub.usagePercent >= 0 ? ` · ${sub.usagePercent.toFixed(1)}%` : ""}`;
    }
  }

  const modeBadge = formatProxyModeLabel(snapshot.proxyMode, dict);
  const isRunning = snapshot.status === "running";
  const hasMode = isRunning && Boolean(snapshot.proxyMode) && snapshot.proxyMode.toLowerCase() !== "unknown";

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

      <div class="cp-compact-body">
        <div class="cp-kv-row">
          <span class="cp-kv-label">{dict.currentProxy}</span>
          <span class="cp-kv-value" title={snapshot.proxy.chain?.join(" → ") || nodeName}>
            {nodeName}
          </span>
        </div>

        <div class="cp-speed-grid">
          <div class="cp-speed-card">
            <span class="cp-speed-head">
              <IconArrowDown size={11} />
              <span>{dict.download}</span>
            </span>
            <div class="cp-speed-val-row cp-speed--down tabular-nums">
              <span class="cp-speed-num">{down.value}</span>
              <span class="cp-speed-unit">{down.unit}</span>
            </div>
          </div>

          <div class="cp-speed-card">
            <span class="cp-speed-head">
              <IconArrowUp size={11} />
              <span>{dict.upload}</span>
            </span>
            <div class="cp-speed-val-row cp-speed--up tabular-nums">
              <span class="cp-speed-num">{up.value}</span>
              <span class="cp-speed-unit">{up.unit}</span>
            </div>
          </div>
        </div>

        {fields.showLatency && (
          <div class="cp-kv-row">
            <span class="cp-kv-label">{dict.latency}</span>
            <span class={`cp-kv-value tabular-nums cp-lat--${latCls}`}>{latStr}</span>
          </div>
        )}

        {fields.showSubscription && (
          <div class="cp-sub-compact">
            <div class="cp-kv-row">
              <span class="cp-kv-label cp-kv-label--truncate" title={sub.name || dict.subscription}>
                {sub.available ? sub.name : dict.subUsage}
              </span>
              <span class="cp-kv-value tabular-nums" style={{ flexShrink: 0 }}>
                {subRight}
              </span>
            </div>
            <SubscriptionProgress percent={barPercent} overQuota={!showRemaining && sub.overQuota} height={5} />
          </div>
        )}

        {fields.showRuntimeBadges && (
          <div class="cp-footer">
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
                {dict.sysProxyShort}
              </span>
              <span class={hasMode ? "cp-status-pill cp-status-pill--mode" : "cp-status-off"}>
                {hasMode ? modeBadge : dict.unknown}
              </span>
            </span>
          </div>
        )}
      </div>
    </>
  );
}
