import type { Dict } from "../i18n";

interface ControllerGuideModalProps {
  dict: Dict;
  compact?: boolean;
  showSettingsButton?: boolean;
  onReconnect: () => void;
  onOpenSettings?: () => void;
  onDismiss: () => void;
}

/**
 * Dismissible popup guiding users to enable Clash Verge Rev's External Controller
 * whenever Mihomo cannot be reached.
 */
export function ControllerGuideModal({
  dict,
  compact = false,
  showSettingsButton = false,
  onReconnect,
  onOpenSettings,
  onDismiss,
}: ControllerGuideModalProps) {
  return (
    <div
      class={`cp-guide-backdrop cp-no-drag ${compact ? "is-compact" : ""}`}
      role="dialog"
      aria-modal="true"
      aria-label={dict.extCtrlTitle}
    >
      <div class="cp-guide-card">
        <div class="cp-guide-head">
          <span class="cp-dot cp-dot--warning" style={{ background: "var(--cp-status-warning)" }} />
          <span class="cp-guide-title">{dict.extCtrlTitle}</span>
        </div>

        <p class="cp-guide-desc">{dict.extCtrlDesc}</p>

        <div class="cp-guide-path">{dict.extCtrlPath}</div>

        {!compact && <p class="cp-guide-hint">{dict.extCtrlHint}</p>}

        <div class="cp-guide-actions">
          <button
            type="button"
            class="cp-guide-btn cp-guide-btn--primary"
            onClick={(e) => {
              e.stopPropagation();
              onReconnect();
            }}
          >
            {dict.extCtrlBtnReconnect}
          </button>
          {showSettingsButton && onOpenSettings && (
            <button
              type="button"
              class="cp-guide-btn"
              onClick={(e) => {
                e.stopPropagation();
                onOpenSettings();
              }}
            >
              {dict.extCtrlBtnSettings}
            </button>
          )}
          <button
            type="button"
            class="cp-guide-btn"
            onClick={(e) => {
              e.stopPropagation();
              onDismiss();
            }}
          >
            {dict.extCtrlBtnDismiss}
          </button>
        </div>
      </div>
    </div>
  );
}
