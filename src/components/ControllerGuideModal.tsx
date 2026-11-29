import type { Dict } from "../i18n";
import type { ConnectionState } from "../mygo";

interface ControllerGuideModalProps {
  status: ConnectionState;
  errorMessage?: string;
  reconnecting?: boolean;
  dict: Dict;
  compact?: boolean;
  showSettingsButton?: boolean;
  onReconnect: () => void;
  onCheckSecret?: () => void;
  onOpenSettings?: () => void;
  onDismiss: () => void;
}

/**
 * Dismissible popup explaining the exact Mihomo controller connection failure
 * (offline vs. secret mismatch), supporting in-place reconnecting feedback
 * and direct navigation to Data Source settings for authentication errors.
 */
export function ControllerGuideModal({
  status,
  errorMessage,
  reconnecting = false,
  dict,
  compact = false,
  showSettingsButton = false,
  onReconnect,
  onCheckSecret,
  onOpenSettings,
  onDismiss,
}: ControllerGuideModalProps) {
  const isAuthError = status === "unauthorized";
  const title = isAuthError ? dict.extAuthTitle : dict.extCtrlTitle;
  const desc = isAuthError ? dict.extAuthDesc : dict.extCtrlDesc;
  const pathText = isAuthError ? dict.extAuthPath : dict.extCtrlPath;
  const hint = isAuthError ? dict.extAuthHint : dict.extCtrlHint;
  const trimmedErr = (errorMessage || "").trim();

  return (
    <div
      class={`cp-guide-backdrop cp-no-drag ${compact ? "is-compact" : ""}`}
      role="dialog"
      aria-modal="true"
      aria-label={title}
    >
      <div class="cp-guide-card">
        <div class="cp-guide-head">
          <span
            class={`cp-dot ${isAuthError ? "cp-dot--unauthorized" : "cp-dot--disconnected"}`}
            style={{ background: isAuthError ? "var(--cp-status-error)" : "var(--cp-status-warning)" }}
          />
          <span class="cp-guide-title">{title}</span>
        </div>

        <p class="cp-guide-desc">{desc}</p>

        <div class="cp-guide-path">{pathText}</div>

        {trimmedErr && !reconnecting && (
          <div class="cp-guide-error" title={trimmedErr}>
            {trimmedErr}
          </div>
        )}

        {!compact && <p class="cp-guide-hint">{hint}</p>}

        <div class="cp-guide-actions">
          {isAuthError ? (
            <>
              <button
                type="button"
                class="cp-guide-btn cp-guide-btn--primary"
                onClick={(e) => {
                  e.stopPropagation();
                  if (onCheckSecret) {
                    onCheckSecret();
                  } else if (onOpenSettings) {
                    onOpenSettings();
                  }
                }}
              >
                {dict.extAuthBtnCheckSecret}
              </button>
              <button
                type="button"
                class="cp-guide-btn"
                disabled={reconnecting}
                onClick={(e) => {
                  e.stopPropagation();
                  onReconnect();
                }}
              >
                {reconnecting ? dict.extCtrlBtnReconnecting : dict.extCtrlBtnReconnect}
              </button>
            </>
          ) : (
            <>
              <button
                type="button"
                class="cp-guide-btn cp-guide-btn--primary"
                disabled={reconnecting}
                onClick={(e) => {
                  e.stopPropagation();
                  onReconnect();
                }}
              >
                {reconnecting ? dict.extCtrlBtnReconnecting : dict.extCtrlBtnReconnect}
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
            </>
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
