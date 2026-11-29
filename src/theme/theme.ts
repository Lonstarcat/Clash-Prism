export type ThemeName = "obsidian" | "warm" | "crystal" | "alabaster" | "system";
export type ResolvedTheme = "obsidian" | "warm" | "crystal" | "alabaster";
export type AccentName = "default" | "cobalt" | "iris" | "amber" | "mono" | "prism";
export type MonitorMode = "minimal" | "compact" | "full";

export interface ThemeMeta {
  id: ResolvedTheme;
  nameEn: string;
  nameZh: string;
  bg: string;
  surface: string;
  elevated: string;
  text: string;
  accent: string;
  isDark: boolean;
}

export const THEME_LIST: ThemeMeta[] = [
  {
    id: "obsidian",
    nameEn: "Obsidian",
    nameZh: "深空黑曜",
    bg: "#0E0E11",
    surface: "#141418",
    elevated: "#1C1C22",
    text: "#F2F2F5",
    accent: "#669DF6",
    isDark: true,
  },
  {
    id: "warm",
    nameEn: "Warm",
    nameZh: "暖炭玄岩",
    bg: "#141413",
    surface: "#1B1A18",
    elevated: "#22201D",
    text: "#F2EFE9",
    accent: "#D97757",
    isDark: true,
  },
  {
    id: "crystal",
    nameEn: "Crystal",
    nameZh: "白昼冷晶",
    bg: "#F4F7FB",
    surface: "#FFFFFF",
    elevated: "#E9EFF8",
    text: "#0F172A",
    accent: "#2563EB",
    isDark: false,
  },
  {
    id: "alabaster",
    nameEn: "Alabaster",
    nameZh: "暖白画册",
    bg: "#F6F4EE",
    surface: "#FFFFFF",
    elevated: "#F1ECE2",
    text: "#241F1A",
    accent: "#D97757",
    isDark: false,
  },
];

export interface AccentMeta {
  id: AccentName;
  nameEn: string;
  nameZh: string;
  swatch: string;
}

export const ACCENT_LIST: AccentMeta[] = [
  { id: "default", nameEn: "Default", nameZh: "主题默认", swatch: "var(--cp-accent-primary)" },
  { id: "cobalt", nameEn: "Cobalt", nameZh: "钴蓝", swatch: "#4285F4" },
  { id: "iris", nameEn: "Iris", nameZh: "鸢尾紫", swatch: "#9B72CB" },
  { id: "amber", nameEn: "Amber", nameZh: "琥珀金", swatch: "#FBBC04" },
  { id: "mono", nameEn: "Mono", nameZh: "银钛单色", swatch: "#94A3B8" },
  { id: "prism", nameEn: "Prism", nameZh: "棱镜折射", swatch: "linear-gradient(135deg, #4285F4, #38BDF8, #9B72CB, #E8799B)" },
];

export function resolveTheme(
  theme: ThemeName,
  darkTheme: ThemeName,
  lightTheme: ThemeName,
  isSystemDark: boolean
): ResolvedTheme {
  if (theme === "system") {
    if (isSystemDark) {
      return darkTheme === "warm" ? "warm" : "obsidian";
    }
    return lightTheme === "alabaster" ? "alabaster" : "crystal";
  }
  if (theme === "warm" || theme === "crystal" || theme === "alabaster") {
    return theme;
  }
  return "obsidian";
}

export function applyThemeToDOM(
  theme: ThemeName,
  darkTheme: ThemeName,
  lightTheme: ThemeName,
  accent: AccentName,
  isSystemDark: boolean
): ResolvedTheme {
  const resolved = resolveTheme(theme, darkTheme, lightTheme, isSystemDark);
  const root = document.documentElement;
  root.setAttribute("data-theme", resolved);
  root.setAttribute("data-accent", accent || "default");
  return resolved;
}
