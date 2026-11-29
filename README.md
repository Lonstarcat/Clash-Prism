<div align="center">

<img src="resources/icon-256.png" width="96" alt="Clash Prism" />

# Clash Prism

**Lightweight, modern, cross-platform floating desktop monitor and traffic analyzer for Clash / Mihomo — visually inspired by [Obsidian Prism](https://github.com/RMvdesi/obsidian-prism) (special thanks to [@RMvdesi](https://github.com/RMvdesi)).**

English · [简体中文](README.zh-CN.md) · [Mini Monitor Guide](docs/MINI_MONITOR.md)

</div>

## Overview

**Clash Prism** is an independent, clean-room desktop utility built with **Go + MyGo + Preact + TypeScript + Vite**. It combines two complementary workflows powered by a single shared telemetry engine and SQLite database:

1. **Floating Desktop Monitor** — A frameless, freely draggable, natively always-on-top desktop widget with 3 live-switchable layouts (**Minimal Bar**, **Compact Monitor**, **Full Monitor**), **magnetic screen edge snapping**, **click-through mode**, and 4 optical themes inspired by [Obsidian Prism](https://github.com/RMvdesi/obsidian-prism).
2. **Traffic Analytics Dashboard** — Overview, per-application, per-domain, per-node, subscription usage, real-time connections, searchable access log, and CSV export.

## Relationship, Attribution & Acknowledgements

- **Clean-room implementation**: All source code in this repository is written independently under the [MIT License](LICENSE).
- **Visual design & special thanks**: The UI visual language, 4-theme optical palette (Obsidian / Warm / Crystal / Alabaster), and restrained graphite surface aesthetic are heavily inspired by **[Obsidian Prism](https://github.com/RMvdesi/obsidian-prism)**. Huge thanks to **[@RMvdesi](https://github.com/RMvdesi)** for creating such an inspiring optical design system! All styles in Clash Prism are implemented from scratch with independent CSS design tokens.
- **Functional inspiration**: Inspired by [clash-traffic](https://github.com/lufficc/clash-traffic), designed to pair with [Clash Verge Rev](https://github.com/clash-verge-rev/clash-verge-rev) and the [Mihomo](https://github.com/MetaCubeX/mihomo) proxy kernel.
- Clash Prism is **not** officially affiliated with or endorsed by Clash Verge Rev, Mihomo, clash-traffic, or Obsidian Prism.

## Features

### Three Floating Monitor Modes
All three modes share one native window, one collector, one bounded ring buffer, and one theme engine — switching modes never resets traffic history, lock state, or pin state:

- **Minimal Bar (`448 × 40`)**: Single-line compact bar displaying core status indicator, current proxy node (with hover tooltip), latest valid latency, real-time download/upload speed, and Lock / Pin / Settings controls.
- **Compact Monitor (`320 × 272`, default)**: Two-column live speed focus, current proxy & latency, subscription quota with prismatic gradient progress bar, and runtime badges (`TUN · SYS · RULE`).
- **Full Monitor (`356 × 524`)**: Adds a 60s (configurable 30s / 60s / 120s) dual-curve SVG live traffic chart, 2×2 runtime stats (active connections, Mihomo kernel memory, core cumulative download/upload), detailed subscription remaining quota & expiry date, and system proxy / TUN status bar.

### Four Themes + Six Accent Colors
- **Obsidian** (`#0E0E11` / `#669DF6`) — Default cool smoked obsidian dark theme.
- **Warm** (`#141413` / `#D97757`) — Warm charcoal dark theme for low-blue-light night use.
- **Crystal** (`#F4F7FB` / `#2563EB`) — Crisp cool daylight theme.
- **Alabaster** (`#F6F4EE` / `#D97757`) — Soft warm paper daylight theme.
- **Follow System**: Automatically switches between your chosen dark & light theme pair.
- **Accents**: Default, Cobalt, Iris, Amber, Mono, and Prism.

### Lock Position vs. Always on Top
Lock and Always on Top are **completely independent** controls always visible in all 3 modes:

| Lock Position | Always on Top | Window Behavior |
| :---: | :---: | :--- |
| Off | Off | Freely draggable, regular window Z-order |
| Off | On *(default)* | Freely draggable, floats above normal apps via native OS API |
| On | Off | Position locked, regular Z-order, all buttons remain clickable |
| On | On | Position locked, floats above normal apps, all buttons remain clickable |

### Usage Tips
- **Dragging & Magnetic Edge Snap**: Drag anywhere on the floating monitor outside buttons/controls. When **Magnetic Screen Edge Snap** is enabled (default `18 px`), releasing near a display work-area edge smoothly snaps flush without blocking multi-display drags.
- **Click-Through Mode**: Powered by native MyGo `SetIgnoreMouseEvents`. When enabled, mouse clicks pass directly through the monitor to underlying apps; toggle it back off anytime via the **system tray / menu bar**, **Settings → Window**, or the global shortcut **`CmdOrCtrl+Alt+P`** (`⌘⌥P` on macOS / `Ctrl+Alt+P` on Windows).
- **Policy Group & Subscription**: Open **Settings → Data Source** to switch between `Auto` and any specific Mihomo policy group or subscription.
- **Reset Window Position**: Use the system tray / menu bar item **Reset Monitor Position** or **Settings → Window → Reset Position** to snap back to the primary display's top-right work area.
- **Connecting to Mihomo**: Auto-discovers Clash Verge Rev (`verge.yaml`, `clash-verge.yaml`, `profiles.yaml`, Unix socket `/tmp/verge/verge-mihomo.sock` on macOS, Named Pipe on Windows, or `127.0.0.1:9097`). Manual endpoint + secret override is also supported. Clash Prism is **strictly read-only** and never modifies Mihomo or Clash Verge Rev configs.

## Data Isolation & Signed Auto Updates
- Config, SQLite database (`traffic.db`), and logs are stored in Clash Prism's own isolated directory (`~/Library/Application Support/Clash Prism` on macOS, `%APPDATA%\Clash Prism` on Windows) and never touch Clash Traffic data.
- **Independent Signed Auto Updates**: Configured for `Lonstarcat/Clash-Prism` with **Ed25519 signature verification** (`updates.publicKey` in `mygo.config.ts`) via GitHub Releases, with toggles for automatic checks, automatic downloads, and prereleases in **Settings → About**. See [.github/workflows/release.yml](.github/workflows/release.yml) for CI release automation.

## Supported Platforms
- **macOS**: macOS 13.0+ (Apple Silicon built & tested; Universal / Intel packaging supported via MyGo)
- **Windows**: Windows 10 / 11 x64 & ARM64 (Go cross-compilation verified; native Windows desktop UI behavior marked *Pending Platform Verification* until tested on a Windows host)

## Local Development & Build

Prerequisites: **Go 1.25+** and **Bun 1.2+**.

```bash
# Install frontend dependencies
bun install

# Generate Go <-> TypeScript bindings
bun run generate

# Start desktop dev mode with live reload
bun run dev

# Run tests & typecheck
go test ./...
bun run test:web
bun run typecheck

# Build frontend & package native desktop app into build/
bun run build:web
bun run build
```

## Known Limitations
- macOS native full-screen Spaces may restrict floating windows depending on OS policies.
- Windows runtime window testing (DPI scaling, multi-monitor, Named Pipe) is currently pending verification on a physical Windows machine.
- Read-only monitoring only in v0.1.0 (switching proxy nodes, toggling TUN/System Proxy from the monitor are planned for v2).

## License
Released under the [MIT License](LICENSE).
