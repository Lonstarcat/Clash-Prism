import { MinimalBar } from "../monitor/MinimalBar";
import { CompactMonitor } from "../monitor/CompactMonitor";
import { FullMonitor } from "../monitor/FullMonitor";
import { buildPreviewConfig, buildPreviewSnapshot } from "../utils/previewData";
import { THEME_LIST, type ResolvedTheme } from "../theme/theme";
import { getDict } from "../i18n";
import "../monitor/monitor.css";

/**
 * Dev/QA visual matrix view (`/?view=gallery&preview=1`) rendering all 12
 * Mode × Theme combinations side-by-side for visual regression verification.
 */
export function GalleryApp() {
  const params = new URLSearchParams(window.location.search);
  const section = params.get("section") || "modes"; // "modes" | "themes"
  const lang = params.get("lang") === "en" ? "en" : "zh-CN";
  const dict = getDict(lang);
  const snap = buildPreviewSnapshot(params.get("scenario") || "normal");
  const noop = () => {};

  if (section === "themes") {
    return (
      <div
        style={{
          background: "#070709",
          minHeight: "100vh",
          padding: "24px",
          display: "grid",
          gridTemplateColumns: "repeat(2, 340px)",
          gap: "24px",
          justifyContent: "center",
          overflow: "auto",
        }}
      >
        {THEME_LIST.map((t) => {
          const cfg = buildPreviewConfig(new URLSearchParams(`mode=compact&theme=${t.id}&lang=${lang}`));
          return (
            <div key={t.id} style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
              <div style={{ color: "#C4C4CE", fontSize: "13px", fontWeight: 500 }}>
                {t.nameZh} · {t.nameEn} ({t.bg} / {t.accent})
              </div>
              <div data-theme={t.id} data-accent="default" style={{ width: "320px", height: "272px" }}>
                <div class="cp-monitor-shell">
                  <CompactMonitor
                    config={cfg}
                    snapshot={snap}
                    dict={dict}
                    onCycleMode={noop}
                    onToggleLock={noop}
                    onTogglePin={noop}
                    onOpenSettings={noop}
                  />
                </div>
              </div>
            </div>
          );
        })}
      </div>
    );
  }

  const theme = (params.get("theme") as ResolvedTheme) || "obsidian";
  const cfgMin = buildPreviewConfig(new URLSearchParams(`mode=minimal&theme=${theme}&lang=${lang}`));
  const cfgCmp = buildPreviewConfig(new URLSearchParams(`mode=compact&theme=${theme}&lang=${lang}`));
  const cfgFull = buildPreviewConfig(new URLSearchParams(`mode=full&theme=${theme}&lang=${lang}`));

  return (
    <div
      style={{
        background: "#070709",
        minHeight: "100vh",
        padding: "24px",
        display: "flex",
        gap: "28px",
        justifyContent: "center",
        alignItems: "flex-start",
        overflow: "auto",
      }}
    >
      <div style={{ display: "flex", flexDirection: "column", gap: "20px" }}>
        <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
          <div style={{ color: "#C4C4CE", fontSize: "12.5px" }}>Mode A · 极简横条 / Minimal Bar (448×40)</div>
          <div data-theme={theme} data-accent="default" style={{ width: "448px", height: "40px" }}>
            <div class="cp-monitor-shell">
              <MinimalBar
                config={cfgMin}
                snapshot={snap}
                dict={dict}
                onCycleMode={noop}
                onToggleLock={noop}
                onTogglePin={noop}
                onOpenSettings={noop}
              />
            </div>
          </div>
        </div>

        <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
          <div style={{ color: "#C4C4CE", fontSize: "12.5px" }}>Mode B · 紧凑监控 / Compact Monitor (320×272)</div>
          <div data-theme={theme} data-accent="default" style={{ width: "320px", height: "272px" }}>
            <div class="cp-monitor-shell">
              <CompactMonitor
                config={cfgCmp}
                snapshot={snap}
                dict={dict}
                onCycleMode={noop}
                onToggleLock={noop}
                onTogglePin={noop}
                onOpenSettings={noop}
              />
            </div>
          </div>
        </div>
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: "8px" }}>
        <div style={{ color: "#C4C4CE", fontSize: "12.5px" }}>Mode C · 完整监控 / Full Monitor (356×524)</div>
        <div data-theme={theme} data-accent="default" style={{ width: "356px", height: "524px" }}>
          <div class="cp-monitor-shell">
            <FullMonitor
              config={cfgFull}
              snapshot={snap}
              dict={dict}
              windowVisible
              onCycleMode={noop}
              onToggleLock={noop}
              onTogglePin={noop}
              onOpenSettings={noop}
            />
          </div>
        </div>
      </div>
    </div>
  );
}
