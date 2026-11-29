import { useEffect, useState } from "preact/hooks";
import { isMyGo, onLocaleChange } from "mygo-runtime";
import {
  MonitorService,
  events,
  type AppConfig,
  type MonitorSnapshot,
  type SystemInfo,
} from "../mygo";
import { applyThemeToDOM, type ResolvedTheme } from "../theme/theme";
import { getDict, resolveLang, type Dict, type Lang } from "../i18n";
import { buildPreviewConfig, buildPreviewSnapshot } from "../utils/previewData";

export interface AppState {
  config: AppConfig | null;
  snapshot: MonitorSnapshot | null;
  systemInfo: SystemInfo | null;
  resolvedTheme: ResolvedTheme;
  lang: Lang;
  dict: Dict;
  windowVisible: boolean;
  settingsVisible: boolean;
  isPreview: boolean;
  setConfigLocal: (cfg: AppConfig) => void;
}

function isMyGoRuntimeAvailable(): boolean {
  if (typeof window === "undefined") return false;
  const w = window as unknown as {
    __mygo?: unknown;
    webkit?: { messageHandlers?: unknown };
    chrome?: { webview?: unknown };
  };
  return Boolean(w.__mygo || w.webkit?.messageHandlers || w.chrome?.webview);
}

export function useAppState(): AppState {
  const params = typeof window !== "undefined" ? new URLSearchParams(window.location.search) : new URLSearchParams();
  const isPreview = params.get("preview") === "1" || (!isMyGoRuntimeAvailable() && params.get("preview") !== "0");

  const [config, setConfig] = useState<AppConfig | null>(() =>
    isPreview ? buildPreviewConfig(params) : null
  );
  const [snapshot, setSnapshot] = useState<MonitorSnapshot | null>(() =>
    isPreview ? buildPreviewSnapshot(params.get("scenario") || "normal") : null
  );
  const [systemInfo, setSystemInfo] = useState<SystemInfo | null>(null);
  const [runtimeLocale, setRuntimeLocale] = useState<string | undefined>(() =>
    typeof window !== "undefined" && isMyGo() ? window.mygo?.locale : undefined
  );
  const [isSystemDark, setIsSystemDark] = useState<boolean>(() => {
    if (typeof window !== "undefined" && window.matchMedia) {
      return window.matchMedia("(prefers-color-scheme: dark)").matches;
    }
    return true;
  });
  const [windowVisible, setWindowVisible] = useState<boolean>(true);
  const [settingsVisible, setSettingsVisible] = useState<boolean>(false);
  const [resolvedTheme, setResolvedTheme] = useState<ResolvedTheme>("obsidian");

  useEffect(() => {
    if (isPreview) return;

    let alive = true;

    Promise.all([
      MonitorService.getConfig(),
      MonitorService.getSnapshot(),
      MonitorService.getSystemInfo(),
    ])
      .then(([cfg, snap, info]) => {
        if (!alive) return;
        setConfig(cfg);
        setSnapshot(snap);
        setSystemInfo(info);
        setIsSystemDark(info.isSystemDark);
        setSettingsVisible(Boolean(info.settingsVisible));
      })
      .catch(() => {
        // Keep null/connecting state; never mask production errors with fake data.
      });

    const offTick = events.monitorTick.on((snap) => {
      if (alive) setSnapshot(snap);
    });
    const offCfg = events.configChanged.on((cfg) => {
      if (alive) setConfig(cfg);
    });
    const offTheme = events.themeSystem.on((payload) => {
      if (alive) setIsSystemDark(payload.isDark);
    });
    const offVis = events.windowVisibility.on((payload) => {
      if (!alive) return;
      if (payload.view === "monitor") {
        setWindowVisible(payload.visible);
      } else if (payload.view === "settings") {
        setSettingsVisible(payload.visible);
      }
    });
    const offLocale = isMyGo()
      ? onLocaleChange((tag) => {
          if (alive) {
            setRuntimeLocale(tag);
            MonitorService.getSystemInfo()
              .then((info) => {
                if (alive) setSystemInfo(info);
              })
              .catch(() => {});
          }
        })
      : () => {};

    const mq = window.matchMedia ? window.matchMedia("(prefers-color-scheme: dark)") : null;
    const onMq = (e: MediaQueryListEvent) => {
      if (alive) setIsSystemDark(e.matches);
    };
    mq?.addEventListener("change", onMq);

    return () => {
      alive = false;
      offTick();
      offCfg();
      offTheme();
      offVis();
      offLocale();
      mq?.removeEventListener("change", onMq);
    };
  }, [isPreview]);

  useEffect(() => {
    const theme = config?.monitor.theme || "obsidian";
    const darkTheme = config?.monitor.darkTheme || "obsidian";
    const lightTheme = config?.monitor.lightTheme || "crystal";
    const accent = config?.monitor.accentColor || "default";
    const res = applyThemeToDOM(theme, darkTheme, lightTheme, accent, isSystemDark);
    setResolvedTheme(res);
  }, [
    config?.monitor.theme,
    config?.monitor.darkTheme,
    config?.monitor.lightTheme,
    config?.monitor.accentColor,
    isSystemDark,
  ]);

  const lang = resolveLang(config?.general.language || "system", systemInfo?.systemLocale || runtimeLocale);
  const dict = getDict(lang);

  useEffect(() => {
    if (typeof document !== "undefined") {
      document.documentElement.lang = lang;
    }
  }, [lang]);

  return {
    config,
    snapshot,
    systemInfo,
    resolvedTheme,
    lang,
    dict,
    windowVisible,
    settingsVisible,
    isPreview,
    setConfigLocal: setConfig,
  };
}
