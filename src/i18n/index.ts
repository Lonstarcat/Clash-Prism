export type Lang = "zh-CN" | "en";

const zhCN = {
  appName: "Clash Prism",
  // Window controls
  windowControls: "窗口控制",
  switchMode: "切换显示模式",
  switchModeTooltip: "切换显示模式：{current} → {next}",
  lockPosition: "固定位置",
  unlockPosition: "解除固定",
  alwaysOnTopOn: "取消置顶",
  alwaysOnTopOff: "始终置顶",
  openSettings: "设置",
  // Monitor labels
  currentProxy: "当前节点",
  currentProxyCaps: "当前代理",
  latency: "节点延迟",
  download: "下载",
  upload: "上传",
  downloadCaps: "下载",
  uploadCaps: "上传",
  chartAgo: "{sec}秒前",
  chartNow: "现在",
  chartAriaLabel: "实时流量图表",
  subscription: "当前订阅",
  subUsage: "订阅用量",
  subUsedTitle: "已用流量",
  subRemaining: "订阅剩余流量",
  subRemainingShort: "剩余",
  subUsed: "已用",
  subExpiry: "到期时间",
  subUnlimited: "无限流量",
  subExpired: "已过期",
  subDaysLeft: "剩余 {days} 天",
  subUnknown: "未识别订阅",
  subNoQuota: "无套餐数据",
  activeConnections: "活跃连接",
  coreMemory: "内核内存",
  sessionDownload: "累计下载",
  sessionUpload: "累计上传",
  todayDownload: "今日下载",
  todayUpload: "今日上传",
  scopeCore: "本次内核",
  scopeToday: "今日",
  sysProxy: "系统代理",
  sysProxyShort: "系统代理",
  tun: "TUN",
  on: "开",
  off: "关",
  unknown: "—",
  modeRule: "规则",
  modeGlobal: "全局",
  modeDirect: "直连",
  groupSelector: "手动选择",
  groupURLTest: "自动测速",
  groupFallback: "故障转移",
  groupLoadBalance: "负载均衡",
  groupDirect: "直连",
  groupReject: "拒绝",
  // Connection status
  statusRunning: "内核运行中",
  statusConnecting: "正在连接…",
  statusReconnecting: "重连中…",
  statusDisconnected: "内核未连接",
  statusUnauthorized: "鉴权失败",
  statusStale: "数据已过期",
  statusUnsupported: "接口不支持",
  dynamicRouting: "动态分流",
  // Modes
  modeMinimal: "极简横条",
  modeCompact: "紧凑监控",
  modeFull: "完整监控",
  // Settings
  settingsTitle: "Clash Prism 设置",
  tabAppearance: "外观与布局",
  tabBehavior: "窗口行为",
  tabData: "数据源与监控",
  tabAbout: "关于",
  monitorMode: "悬浮窗模式",
  themeLabel: "主题配色",
  themeSystem: "跟随系统",
  darkPair: "深色主题",
  lightPair: "浅色主题",
  accentLabel: "强调色",
  opacityLabel: "窗口透明度",
  scaleLabel: "窗口缩放",
  lockToggle: "固定窗口位置",
  lockDesc: "禁止拖动位置，按钮与交互保持可用",
  pinToggle: "窗口始终置顶",
  pinDesc: "通过原生窗口层级保持在普通应用前方",
  resetPosition: "恢复默认位置",
  resetDefaults: "恢复默认设置",
  openDashboard: "打开完整 Dashboard",
  hideMonitor: "隐藏悬浮监控器",
  showMonitor: "显示悬浮监控器",
  connectionMode: "连接方式",
  connAuto: "自动发现 (Clash Verge Rev)",
  connManual: "手动指定控制器",
  endpointLabel: "控制器地址",
  secretLabel: "Secret（可选）",
  testConnection: "测试连接",
  saveReconnect: "保存并重连",
  savedReconnecting: "已保存，正在重连…",
  testConnOk: "连接成功（{ver}）",
  testConnFail: "连接失败：{err}",
  proxyGroupLabel: "关注策略组",
  subscriptionLabel: "关注订阅",
  showRemainingQuota: "显示剩余用量",
  showRemainingQuotaDesc: "关闭时显示已用流量（如 80.1 / 150 GB），开启后显示剩余流量",
  autoOption: "自动识别",
  extCtrlTitle: "未检测到外部控制接口",
  extCtrlDesc: "无法从 Clash Verge Rev 获取实时数据，请先开启外部控制开关：",
  extCtrlPath: "Clash Verge Rev → 设置 → Clash 设置 → 外部控制（External Controller）",
  extCtrlHint: "开启外部控制端口（如 127.0.0.1:9097）或 Unix Socket / Named Pipe 后，点击下方重新连接。",
  extCtrlBtnReconnect: "重新连接",
  extCtrlBtnSettings: "打开设置",
  extCtrlBtnDismiss: "暂不提示",
  extCtrlMiniHint: "请开启外部控制",
  refreshInterval: "刷新频率",
  chartHistory: "流量图历史",
  visibleFields: "监控显示字段",
  languageLabel: "界面语言",
  showInDock: "在 Dock 中显示图标",
  launchAtLogin: "开机自动启动",
  showTraySpeed: "菜单栏显示实时网速",
  dataDirLabel: "独立数据目录",
  autoUpdateLabel: "自动更新",
  autoUpdateDisabled: "已禁用（独立净室构建，无上游更新通道）",
  aboutSubtitle: "跨平台 Clash / Mihomo 桌面悬浮监控与流量分析工具",
  licenseLabel: "许可证与声明",
  licenseNotice: "MIT 许可证（独立净室实现）。功能灵感参考 clash-traffic，面向 Clash Verge Rev 与 Mihomo 设计，光学主题语言受 Obsidian Prism 启发并从零独立实现。本项目与上述任何项目均无官方隶属关系。",
  unknownError: "未知错误",
  // Dashboard
  dashOverview: "流量概览",
  dashApps: "应用程序",
  dashDomains: "域名统计",
  dashNodes: "代理节点",
  dashSubscriptions: "订阅统计",
  dashLive: "实时连接",
  dashRecords: "访问记录",
  range24h: "24小时",
  range7d: "7天",
  range30d: "30天",
  rangeAll: "全部",
  refresh: "刷新",
  appsAndDomains: "{apps} 个应用 · {domains} 个域名",
  bucketsCount: "{count} 个时段",
  colShare: "占比",
  proxyOnly: "仅代理流量",
  allTraffic: "全部流量",
  exportCSV: "导出 CSV",
  clearHistory: "清空历史",
  searchPlaceholder: "搜索应用、域名、节点或规则…",
  colName: "名称",
  colDownload: "下载",
  colUpload: "上传",
  colTotal: "总计",
  colConns: "连接数",
  colApp: "应用",
  colHost: "目标主机",
  colNode: "节点",
  colRule: "规则",
  colTime: "时间",
  noData: "暂无统计数据",
  providerQuotaTitle: "机场套餐用量（来源：订阅提供者）",
  localCountTitle: "Clash Prism 本地统计（来源：本机 SQLite）",
};

const en: typeof zhCN = {
  appName: "Clash Prism",
  windowControls: "Window controls",
  switchMode: "Switch display mode",
  switchModeTooltip: "Switch mode: {current} → {next}",
  lockPosition: "Lock position",
  unlockPosition: "Unlock position",
  alwaysOnTopOn: "Unpin window",
  alwaysOnTopOff: "Always on top",
  openSettings: "Settings",
  currentProxy: "Current Proxy",
  currentProxyCaps: "CURRENT PROXY",
  latency: "Latency",
  download: "Download",
  upload: "Upload",
  downloadCaps: "DOWNLOAD",
  uploadCaps: "UPLOAD",
  chartAgo: "{sec}s ago",
  chartNow: "Now",
  chartAriaLabel: "Real-time traffic chart",
  subscription: "Subscription",
  subUsage: "Plan Usage",
  subUsedTitle: "Used Quota",
  subRemaining: "Remaining",
  subRemainingShort: "Left",
  subUsed: "Used",
  subExpiry: "Expires",
  subUnlimited: "Unlimited",
  subExpired: "Expired",
  subDaysLeft: "{days}d left",
  subUnknown: "No subscription",
  subNoQuota: "No quota info",
  activeConnections: "Active Conns",
  coreMemory: "Core Memory",
  sessionDownload: "Core Down",
  sessionUpload: "Core Up",
  todayDownload: "Today Down",
  todayUpload: "Today Up",
  scopeCore: "Session",
  scopeToday: "Today",
  sysProxy: "Sys Proxy",
  sysProxyShort: "SYS",
  tun: "TUN",
  on: "ON",
  off: "OFF",
  unknown: "—",
  modeRule: "RULE",
  modeGlobal: "GLOBAL",
  modeDirect: "DIRECT",
  groupSelector: "Selector",
  groupURLTest: "URLTest",
  groupFallback: "Fallback",
  groupLoadBalance: "LoadBalance",
  groupDirect: "Direct",
  groupReject: "Reject",
  statusRunning: "Running",
  statusConnecting: "Connecting…",
  statusReconnecting: "Reconnecting…",
  statusDisconnected: "Disconnected",
  statusUnauthorized: "Unauthorized",
  statusStale: "Stale Data",
  statusUnsupported: "Unsupported",
  dynamicRouting: "Dynamic",
  modeMinimal: "Minimal Bar",
  modeCompact: "Compact Monitor",
  modeFull: "Full Monitor",
  settingsTitle: "Clash Prism Settings",
  tabAppearance: "Appearance",
  tabBehavior: "Window",
  tabData: "Data Source",
  tabAbout: "About",
  monitorMode: "Monitor Mode",
  themeLabel: "Theme",
  themeSystem: "System",
  darkPair: "Dark Theme",
  lightPair: "Light Theme",
  accentLabel: "Accent Color",
  opacityLabel: "Window Opacity",
  scaleLabel: "Window Scale",
  lockToggle: "Lock Window Position",
  lockDesc: "Prevent dragging while keeping all buttons interactive",
  pinToggle: "Always on Top",
  pinDesc: "Float above regular windows using native OS window level",
  resetPosition: "Reset Position",
  resetDefaults: "Reset Defaults",
  openDashboard: "Open Full Dashboard",
  hideMonitor: "Hide Monitor",
  showMonitor: "Show Monitor",
  connectionMode: "Connection Mode",
  connAuto: "Auto-discover (Clash Verge Rev)",
  connManual: "Manual Controller",
  endpointLabel: "Controller Endpoint",
  secretLabel: "Secret (optional)",
  testConnection: "Test Connection",
  saveReconnect: "Save & Reconnect",
  savedReconnecting: "Saved & reconnecting…",
  testConnOk: "Connected ({ver})",
  testConnFail: "Connection failed: {err}",
  proxyGroupLabel: "Monitored Proxy Group",
  subscriptionLabel: "Monitored Subscription",
  showRemainingQuota: "Show Remaining Quota",
  showRemainingQuotaDesc: "Off displays used traffic (e.g. 80.1 / 150 GB); On displays remaining quota",
  autoOption: "Auto",
  extCtrlTitle: "External Controller Not Detected",
  extCtrlDesc: "Unable to read live telemetry from Clash Verge Rev. Please enable External Controller:",
  extCtrlPath: "Clash Verge Rev → Settings → Clash Settings → External Controller",
  extCtrlHint: "Enable the controller port (e.g. 127.0.0.1:9097) or Unix Socket / Named Pipe, then click Reconnect.",
  extCtrlBtnReconnect: "Reconnect",
  extCtrlBtnSettings: "Settings",
  extCtrlBtnDismiss: "Dismiss",
  extCtrlMiniHint: "Enable Controller",
  refreshInterval: "Refresh Interval",
  chartHistory: "Chart History",
  visibleFields: "Monitor Fields",
  languageLabel: "Language",
  showInDock: "Show icon in Dock",
  launchAtLogin: "Launch at Login",
  showTraySpeed: "Show speed in menu bar",
  dataDirLabel: "Isolated Data Directory",
  autoUpdateLabel: "Auto Updates",
  autoUpdateDisabled: "Disabled (standalone clean-room build; no upstream update channel)",
  aboutSubtitle: "Cross-platform floating monitor & traffic analyzer for Clash / Mihomo",
  licenseLabel: "License & Notices",
  licenseNotice: "MIT License (Clean-Room Independent Implementation). Functionally inspired by clash-traffic, designed for Clash Verge Rev & Mihomo, with an independently implemented optical theme language inspired by Obsidian Prism. Not officially affiliated with any of those projects.",
  unknownError: "Unknown",
  dashOverview: "Overview",
  dashApps: "Applications",
  dashDomains: "Domains",
  dashNodes: "Proxy Nodes",
  dashSubscriptions: "Subscriptions",
  dashLive: "Live Connections",
  dashRecords: "Access Log",
  range24h: "24H",
  range7d: "7D",
  range30d: "30D",
  rangeAll: "ALL",
  refresh: "Refresh",
  appsAndDomains: "{apps} apps · {domains} domains",
  bucketsCount: "{count} buckets",
  colShare: "Share",
  proxyOnly: "Proxy Only",
  allTraffic: "All Traffic",
  exportCSV: "Export CSV",
  clearHistory: "Clear History",
  searchPlaceholder: "Search app, host, node, or rule…",
  colName: "Name",
  colDownload: "Download",
  colUpload: "Upload",
  colTotal: "Total",
  colConns: "Conns",
  colApp: "App",
  colHost: "Host",
  colNode: "Node",
  colRule: "Rule",
  colTime: "Time",
  noData: "No traffic data yet",
  providerQuotaTitle: "Provider Plan Quota (Subscription-Userinfo)",
  localCountTitle: "Local Counted Traffic (Clash Prism SQLite)",
};

export type Dict = typeof zhCN;

function isIgnoredLocale(tag: string): boolean {
  const lower = tag.toLowerCase();
  return lower === "" || lower === "c" || lower === "posix" || lower.startsWith("c.") || lower.startsWith("posix.");
}

export function resolveLang(pref: string, systemLocale?: string): Lang {
  if (pref === "zh-CN") return "zh-CN";
  if (pref === "en") return "en";

  const candidates: string[] = [];
  if (systemLocale) candidates.push(systemLocale);
  if (typeof window !== "undefined") {
    const mygoLocale = (window as unknown as { mygo?: { locale?: string } }).mygo?.locale;
    if (mygoLocale) candidates.push(mygoLocale);
  }
  if (typeof navigator !== "undefined") {
    if (Array.isArray(navigator.languages)) {
      candidates.push(...navigator.languages);
    }
    if (navigator.language) {
      candidates.push(navigator.language);
    }
  }

  for (const raw of candidates) {
    const loc = raw.trim().toLowerCase();
    if (isIgnoredLocale(loc)) continue;
    return loc.startsWith("zh") ? "zh-CN" : "en";
  }
  return "en";
}

export function getDict(lang: Lang): Dict {
  return lang === "zh-CN" ? zhCN : en;
}

export function formatProxyModeLabel(mode: string | undefined, dict: Dict): string {
  const m = (mode || "").trim().toLowerCase();
  if (m === "rule") return dict.modeRule;
  if (m === "global") return dict.modeGlobal;
  if (m === "direct") return dict.modeDirect;
  if (!m || m === "unknown") return dict.unknown;
  return m.toUpperCase();
}

export function formatGroupTypeLabel(groupType: string | undefined, dict: Dict): string {
  const t = (groupType || "").trim().toLowerCase();
  switch (t) {
    case "selector":
      return dict.groupSelector;
    case "urltest":
      return dict.groupURLTest;
    case "fallback":
      return dict.groupFallback;
    case "loadbalance":
      return dict.groupLoadBalance;
    case "direct":
      return dict.groupDirect;
    case "reject":
      return dict.groupReject;
    default:
      return groupType || "";
  }
}
