import type { Dict } from "../i18n";
import type { MonitorMode } from "../mygo";
import { IconLock, IconLockOpen, IconModeSwitch, IconPin, IconPinOff, IconSettings } from "./Icons";

export const MODE_CYCLE: readonly MonitorMode[] = ["minimal", "compact", "full"];

export function nextMonitorMode(mode: MonitorMode): MonitorMode {
  const idx = MODE_CYCLE.indexOf(mode);
  return MODE_CYCLE[(idx + 1) % MODE_CYCLE.length];
}

function modeLabel(mode: MonitorMode, dict: Dict): string {
  switch (mode) {
    case "minimal":
      return dict.modeMinimal;
    case "full":
      return dict.modeFull;
    default:
      return dict.modeCompact;
  }
}

interface WindowControlsProps {
  mode: MonitorMode;
  modeActive?: boolean;
  locked: boolean;
  alwaysOnTop: boolean;
  settingsOpen?: boolean;
  compact?: boolean;
  dict: Dict;
  onCycleMode: () => void;
  onToggleLock: () => void;
  onTogglePin: () => void;
  onOpenSettings: () => void;
}

/**
 * Unified four-button control cluster always visible across Minimal, Compact, and Full modes:
 * Cycle Mode (4-way arrows), Lock Position, Always on Top, and Settings.
 * Marked cp-no-drag so buttons remain fully clickable whether locked or unlocked.
 */
export function WindowControls({
  mode,
  modeActive = false,
  locked,
  alwaysOnTop,
  settingsOpen = false,
  compact = false,
  dict,
  onCycleMode,
  onToggleLock,
  onTogglePin,
  onOpenSettings,
}: WindowControlsProps) {
  const iconSize = compact ? 13 : 14;
  const nextMode = nextMonitorMode(mode);
  const modeTitle = dict.switchModeTooltip
    .replace("{current}", modeLabel(mode, dict))
    .replace("{next}", modeLabel(nextMode, dict));

  return (
    <div
      class={`cp-controls cp-no-drag ${compact ? "cp-controls--compact" : ""}`}
      role="toolbar"
      aria-label={dict.windowControls}
    >
      <button
        type="button"
        class={`cp-ctrl-btn ${modeActive ? "is-active" : ""}`}
        onClick={(e) => {
          e.stopPropagation();
          onCycleMode();
        }}
        title={modeTitle}
        aria-label={modeTitle}
        aria-pressed={modeActive}
      >
        <IconModeSwitch size={iconSize} filled={modeActive} />
      </button>

      <button
        type="button"
        class={`cp-ctrl-btn ${locked ? "is-active" : ""}`}
        onClick={(e) => {
          e.stopPropagation();
          onToggleLock();
        }}
        title={locked ? dict.unlockPosition : dict.lockPosition}
        aria-label={locked ? dict.unlockPosition : dict.lockPosition}
        aria-pressed={locked}
      >
        {locked ? <IconLock size={iconSize} filled /> : <IconLockOpen size={iconSize} />}
      </button>

      <button
        type="button"
        class={`cp-ctrl-btn ${alwaysOnTop ? "is-active" : ""}`}
        onClick={(e) => {
          e.stopPropagation();
          onTogglePin();
        }}
        title={alwaysOnTop ? dict.alwaysOnTopOn : dict.alwaysOnTopOff}
        aria-label={alwaysOnTop ? dict.alwaysOnTopOn : dict.alwaysOnTopOff}
        aria-pressed={alwaysOnTop}
      >
        {alwaysOnTop ? <IconPin size={iconSize} filled /> : <IconPinOff size={iconSize} />}
      </button>

      <button
        type="button"
        class={`cp-ctrl-btn ${settingsOpen ? "is-active" : ""}`}
        onClick={(e) => {
          e.stopPropagation();
          onOpenSettings();
        }}
        title={dict.openSettings}
        aria-label={dict.openSettings}
        aria-pressed={settingsOpen}
      >
        <IconSettings size={iconSize} filled={settingsOpen} />
      </button>
    </div>
  );
}
