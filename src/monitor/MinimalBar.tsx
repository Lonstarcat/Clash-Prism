import type { AppConfig, MonitorSnapshot } from "../mygo";
import type { Dict } from "../i18n";
import { WindowControls } from "../components/WindowControls";
import { IconArrowDown, IconArrowUp } from "../components/Icons";
import { formatLatency, formatSpeed, latencyTone } from "../utils/format";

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

export function MinimalBar({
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
  const nodeLabel = snapshot.proxy.resolvedNode || (snapshot.status === "running" ? dict.modeDirect : dict.statusDisconnected);
  const latStr = formatLatency(snapshot.proxy.latencyMs, snapshot.proxy.latencyAvailable);
  const latCls = latencyTone(snapshot.proxy.latencyMs, snapshot.proxy.latencyAvailable);
  const dotCls = `cp-dot cp-dot--${snapshot.status}`;

  const isDisconnected = snapshot.status === "disconnected" || snapshot.status === "unauthorized";

  return (
    <div class="cp-minimal">
      <div class="cp-minimal-left">
        <span class={dotCls} title={snapshot.errorMessage || snapshot.status} />
        <span class="cp-minimal-node" title={nodeLabel}>
          {nodeLabel}
        </span>
        {isDisconnected ? (
          <button
            type="button"
            class="cp-mini-guide-btn cp-no-drag"
            onClick={(e) => {
              e.stopPropagation();
              onOpenSettings();
            }}
            title={dict.extCtrlPath}
          >
            {dict.extCtrlMiniHint}
          </button>
        ) : (
          config.monitor.fields.showLatency && (
            <span class={`cp-minimal-lat tabular-nums cp-lat--${latCls}`}>
              {latStr}
            </span>
          )
        )}
      </div>

      <span class="cp-minimal-sep" />

      <div class="cp-minimal-speeds tabular-nums">
        <span class="cp-minimal-rate cp-minimal-rate--down" title={`${dict.download}: ${down.full}`}>
          <IconArrowDown size={11} />
          <span>{down.value} {down.unit}</span>
        </span>
        <span class="cp-minimal-rate cp-minimal-rate--up" title={`${dict.upload}: ${up.full}`}>
          <IconArrowUp size={11} />
          <span>{up.value} {up.unit}</span>
        </span>
      </div>

      <WindowControls
        mode={config.monitor.mode}
        modeActive={modeActive}
        locked={config.monitor.locked}
        alwaysOnTop={config.monitor.alwaysOnTop}
        settingsOpen={settingsOpen}
        compact
        dict={dict}
        onCycleMode={onCycleMode}
        onToggleLock={onToggleLock}
        onTogglePin={onTogglePin}
        onOpenSettings={onOpenSettings}
      />
    </div>
  );
}
