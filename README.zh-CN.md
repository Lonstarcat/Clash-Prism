<div align="center">

<img src="resources/icon-256.png" width="96" alt="Clash Prism" />

# Clash Prism（Clash 棱镜监控器）

**轻量级、现代化、跨平台的 Clash / Mihomo 桌面悬浮监控与流量分析工具 —— 视觉与主题风格参考 [Obsidian Prism](https://github.com/RMvdesi/obsidian-prism)，诚挚感谢原作者 [@RMvdesi](https://github.com/RMvdesi)。**

[English](README.md) · 简体中文 · [悬浮监控器使用说明](docs/MINI_MONITOR.md)

</div>

## 项目定位

**Clash Prism** 是基于 **Go + MyGo + Preact + TypeScript + Vite** 独立净室开发的跨平台桌面监控工具。所有窗口共享同一个后端采集器与本地 SQLite 数据库，不重复统计流量，也不额外启动 Mihomo 内核：

1. **桌面悬浮监控器（核心功能）**：无边框、可自由拖动、支持原生始终置顶、**屏幕边缘磁吸吸附**与**鼠标穿透模式**，提供 **极简横条（Minimal Bar）**、**紧凑监控（Compact Monitor）**、**完整监控（Full Monitor）** 三种实时切换模式，内置四套参考 [Obsidian Prism](https://github.com/RMvdesi/obsidian-prism) 风格的光学主题与六种强调色。
2. **完整流量分析 Dashboard**：流量概览、应用程序流量统计、域名统计、代理节点统计、订阅套餐与本地统计对照、实时连接、可搜索访问记录及 CSV 导出。

## 项目关系、致谢与归属声明

- **独立净室实现**：本仓库全部源码采用 [MIT 许可证](LICENSE) 独立编写，未复制任何无开源许可仓库的源码。
- **视觉风格参考与特别致谢**：本项目的界面视觉语言、四套光学主题配色（Obsidian / Warm / Crystal / Alabaster）及克制的黑曜石微光质感深度参考了 **[Obsidian Prism](https://github.com/RMvdesi/obsidian-prism)** 风格，由衷感谢原作者 **[@RMvdesi](https://github.com/RMvdesi)** 带来的优秀设计灵感！Clash Prism 全部样式均基于独立语义 Design Tokens 从零实现。
- **功能灵感与生态适配**：功能设计参考 [clash-traffic](https://github.com/lufficc/clash-traffic)，主要适配 [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) 与 [Mihomo](https://github.com/MetaCubeX/mihomo) 代理内核。
- 本项目为独立社区作品，与 Clash Verge Rev、Mihomo、clash-traffic 及 Obsidian Prism 无官方隶属关系。

## 核心功能

### 三种悬浮监控模式
三种模式共用同一个悬浮窗口、同一份实时流量 Ring Buffer 与同一套主题系统，切换模式不丢失历史图表、不重置固定与置顶状态：

- **模式 A · 极简横条（`448 × 40`）**：紧凑单行布局，同屏展示内核状态指示灯、当前节点（截断并支持悬停完整提示）、最近有效延迟、实时下载/上传速度与固定/置顶/设置三枚常驻按钮。
- **模式 B · 紧凑监控（`320 × 272`，首次启动默认）**：突出双列实时上下行网速、当前节点与延迟、带棱镜渐变进度条的订阅用量及 `TUN · SYS · RULE` 运行状态。
- **模式 C · 完整监控（`356 × 524`）**：包含当前代理详情、30s/60s/120s 双曲线实时流量图、活跃连接/内核内存/内核累计流量 2×2 指标网格、订阅剩余流量与到期天数、系统代理与 TUN 状态栏。

### 四套主题与六种强调色
- **深空黑曜（Obsidian）** `#0E0E11 / #669DF6`（默认）
- **暖炭玄岩（Warm）** `#141413 / #D97757`
- **白昼冷晶（Crystal）** `#F4F7FB / #2563EB`
- **暖白画册（Alabaster）** `#F6F4EE / #D97757`
- **跟随系统**：自动在自选的深色/浅色主题之间实时切换，无白屏闪烁。
- **强调色**：主题默认、钴蓝、鸢尾紫、琥珀金、银钛单色、棱镜折射；所有进度条统一采用模式 C 棱镜渐变样式并随主题适配。

### 固定位置与始终置顶的区别
三种模式始终常驻展示 **固定（Lock）**、**置顶（Pin）**、**设置（Gear）** 三个按钮，且固定与置顶完全独立：

| 固定位置 | 始终置顶 | 窗口行为 |
| :---: | :---: | :--- |
| 关闭 | 关闭 | 自由拖动，普通窗口层级 |
| 关闭 | 开启（默认） | 自由拖动，原生窗口 API 保持始终置顶 |
| 开启 | 关闭 | 锁定位置不可拖动，普通窗口层级，所有按钮保持可点击 |
| 开启 | 开启 | 锁定位置不可拖动，原生始终置顶，所有按钮保持可点击 |

### 使用说明
- **拖动窗口与边缘磁吸吸附**：在悬浮窗非按钮区域直接拖动；默认开启**屏幕边缘磁吸吸附**（触发距离可在 `8–48 px` 调节，默认 `18 px`），拖动松手后靠近工作区边缘自动贴边对齐，不阻挡跨显示器拖动；点击「固定」按钮可锁定当前位置，再次点击解锁。
- **鼠标穿透模式**：基于 MyGo 原生 `SetIgnoreMouseEvents` 实现，开启后点击直接穿透到下方窗口；可随时通过**系统托盘/菜单栏 → 穿透模式**、**设置 → 窗口行为**或全局快捷键 **`⌘⌥P`（macOS）/ `Ctrl+Alt+P`（Windows）** 一键切换退出。
- **选择策略组 / 订阅**：点击设置图标进入「数据源与监控」，可保持「自动识别」或手动指定策略组与订阅。
- **恢复窗口位置**：在系统托盘/菜单栏点击「恢复默认位置」或在「设置 → 窗口行为 → 恢复默认位置」一键重置至主屏幕右上角安全工作区。
- **连接 Mihomo / Clash Verge Rev**：默认自动只读发现 Clash Verge Rev 配置（`verge.yaml`、`clash-verge.yaml`、`profiles.yaml`、macOS Unix Socket `/tmp/verge/verge-mihomo.sock`、Windows Named Pipe 或 `127.0.0.1:9097`）；亦可在设置中切换为手动指定控制器地址与 Secret。本工具严格只读，不修改代理配置，也不在日志中输出订阅 URL 或 Secret。

## 数据隔离与独立签名自动更新
- 配置、统计数据库（`traffic.db`）和日志均存放在独立目录：macOS `~/Library/Application Support/Clash Prism`，Windows `%APPDATA%\Clash Prism`，绝不覆盖或锁定 Clash Traffic 数据。
- **独立签名自动更新渠道**：已接入 `Lonstarcat/Clash-Prism` 并启用 **Ed25519 强签名校验**（公钥内置于 `mygo.config.ts`，私钥不入库），通过 GitHub Releases 分发，可在「设置 → 关于」控制自动检查、自动下载与测试版开关；CI 发布工作流见 [.github/workflows/release.yml](.github/workflows/release.yml)。

## 本地开发与构建

环境要求：**Go 1.25+**、**Bun 1.2+**。

```bash
# 安装前端依赖
bun install

# 生成 Go <-> TypeScript RPC 绑定
bun run generate

# 启动本地桌面开发环境
bun run dev

# 运行前后端测试与类型检查
go test ./...
bun run test:web
bun run typecheck

# 构建前端并打包当前平台桌面应用（输出至 build/）
bun run build:web
bun run build
```

## 当前已知限制
- macOS 独占全屏应用空间受系统策略限制，悬浮窗覆盖能力取决于系统窗口层级规则。
- Windows 平台已完成 Go 交叉编译检查（x64 / ARM64），但尚未在真实 Windows 桌面主机运行实测（标记为 *Pending Platform Verification*）。
- v0.1.0 定位为只读监控工具，节点切换与系统代理/TUN 快捷开关规划在后续版本实现。

## 许可证
本项目基于 [MIT 许可证](LICENSE) 发布。
