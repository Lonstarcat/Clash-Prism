import { useEffect, useRef, useState } from "preact/hooks";
import { ConnectionService, MonitorService } from "../mygo";
import { useAppState } from "../hooks/useAppState";
import { MinimalBar } from "./MinimalBar";
import { CompactMonitor } from "./CompactMonitor";
import { FullMonitor } from "./FullMonitor";
import { ControllerGuideModal } from "../components/ControllerGuideModal";
import { nextMonitorMode } from "../components/WindowControls";
import "./monitor.css";

export function MonitorApp() {
  const { config, snapshot, dict, windowVisible, settingsVisible, isPreview, setConfigLocal } = useAppState();
  const [guideDismissed, setGuideDismissed] = useState(false);
  const [reconnecting, setReconnecting] = useState(false);
  const [modeApplied, setModeApplied] = useState(false);
  const [settingsPreviewOpen, setSettingsPreviewOpen] = useState(false);
  const modeTimerRef = useRef<number | null>(null);
  const reconnectTimerRef = useRef<number | null>(null);
  const prevStatusRef = useRef<string | undefined>(undefined);

  useEffect(() => {
    return () => {
      if (modeTimerRef.current !== null) {
        window.clearTimeout(modeTimerRef.current);
      }
      if (reconnectTimerRef.current !== null) {
        window.clearTimeout(reconnectTimerRef.current);
      }
    };
  }, []);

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
      // Reconnect attempt finished and failed: re-enable button while keeping modal & reason open.
      setReconnecting(false);
      if (reconnectTimerRef.current !== null) {
        window.clearTimeout(reconnectTimerRef.current);
        reconnectTimerRef.current = null;
      }
    }
  }, [status, reconnecting]);

  if (!config || !snapshot) {
    return (
      <div class="cp-monitor-viewport">
        <div class="cp-monitor-shell" style={{ alignItems: "center", justifyContent: "center" }}>
          <span style={{ fontSize: "12px", color: "var(--cp-text-muted)" }}>
            {dict.statusConnecting}
          </span>
        </div>
      </div>
    );
  }

  const handleCycleMode = async () => {
    const next = nextMonitorMode(config.monitor.mode);
    setModeApplied(true);
    if (modeTimerRef.current !== null) {
      window.clearTimeout(modeTimerRef.current);
    }
    modeTimerRef.current = window.setTimeout(() => {
      setModeApplied(false);
      modeTimerRef.current = null;
    }, 1200);
    if (isPreview) {
      setConfigLocal({ ...config, monitor: { ...config.monitor, mode: next } });
      return;
    }
    const updated = await MonitorService.setMode(next);
    setConfigLocal(updated);
  };

  const handleToggleLock = async () => {
    const next = !config.monitor.locked;
    if (isPreview) {
      setConfigLocal({ ...config, monitor: { ...config.monitor, locked: next } });
      return;
    }
    const updated = await MonitorService.setLocked(next);
    setConfigLocal(updated);
  };

  const handleTogglePin = async () => {
    const next = !config.monitor.alwaysOnTop;
    if (isPreview) {
      setConfigLocal({ ...config, monitor: { ...config.monitor, alwaysOnTop: next } });
      return;
    }
    const updated = await MonitorService.setAlwaysOnTop(next);
    setConfigLocal(updated);
  };

  const handleOpenSettings = () => {
    if (isPreview) {
      setSettingsPreviewOpen((v) => !v);
      return;
    }
    void MonitorService.openSettings();
  };

  const settingsOpen = isPreview ? settingsPreviewOpen : settingsVisible;

  const shellClass = [
    "cp-monitor-shell",
    config.monitor.locked ? "is-locked cp-no-drag" : "cp-drag-region",
    config.monitor.clickThrough ? "is-click-through" : "",
  ]
    .filter(Boolean)
    .join(" ");

  const mode = config.monitor.mode;

  return (
    <div class="cp-monitor-viewport">
      <div class={shellClass} data-mode={mode}>
        {mode === "minimal" && (
          <MinimalBar
            config={config}
            snapshot={snapshot}
            dict={dict}
            modeActive={modeApplied}
            settingsOpen={settingsOpen}
            onCycleMode={handleCycleMode}
            onToggleLock={handleToggleLock}
            onTogglePin={handleTogglePin}
            onOpenSettings={handleOpenSettings}
          />
        )}
        {mode === "compact" && (
          <CompactMonitor
            config={config}
            snapshot={snapshot}
            dict={dict}
            modeActive={modeApplied}
            settingsOpen={settingsOpen}
            onCycleMode={handleCycleMode}
            onToggleLock={handleToggleLock}
            onTogglePin={handleTogglePin}
            onOpenSettings={handleOpenSettings}
          />
        )}
        {mode === "full" && (
          <FullMonitor
            config={config}
            snapshot={snapshot}
            dict={dict}
            windowVisible={windowVisible}
            modeActive={modeApplied}
            settingsOpen={settingsOpen}
            onCycleMode={handleCycleMode}
            onToggleLock={handleToggleLock}
            onTogglePin={handleTogglePin}
            onOpenSettings={handleOpenSettings}
          />
        )}
        {needsControllerGuide && !guideDismissed && mode !== "minimal" && (
          <ControllerGuideModal
            status={snapshot.status}
            errorMessage={snapshot.errorMessage}
            reconnecting={reconnecting}
            dict={dict}
            compact={mode === "compact"}
            showSettingsButton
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
              if (!isPreview) {
                void MonitorService.openSettingsTab("data");
              }
            }}
            onOpenSettings={handleOpenSettings}
            onDismiss={() => {
              setReconnecting(false);
              setGuideDismissed(true);
            }}
          />
        )}
      </div>
    </div>
  );
}
