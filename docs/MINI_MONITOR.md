# Clash Prism Mini Monitor Guide

## Window Modes & Dimensions

| Mode | Logical Size (100% scale) | Primary Use Case |
| :--- | :--- | :--- |
| **Minimal Bar** | `448 × 40` | Ultra-slim top-bar / taskbar companion showing status, node, latency, live speeds, and controls on one line |
| **Compact Monitor** *(default)* | `320 × 272` | Balanced desktop HUD highlighting download/upload rates, node & latency, subscription gradient bar, and runtime badges |
| **Full Monitor** | `356 × 524` | Comprehensive widget adding a 30s/60s/120s dual-curve SVG chart, 2×2 runtime metrics, and subscription expiry details |

## Window Behavior & Multi-Display Recovery
- First launch defaults to **Compact Monitor**, **Obsidian** theme, **Lock = Off**, **Always on Top = On**, positioned at the primary display's top-right work area (`20px` margin).
- Switching modes keeps your right/left edge anchored, preserves lock & pin states, and never restarts the backend collector or clears the traffic chart.
- If an external display is unplugged or resolution changes, Clash Prism automatically clamps the monitor back onto an active display's visible work area.

## Data Honesty Rules
- **Latency**: Uses Mihomo's latest valid positive delay history (`> 0 ms`). Never actively pings every second and never fakes `0 ms` when missing (displays `—`).
- **Subscription Quota**: Strictly sourced from provider `Subscription-Userinfo` / Clash Verge Rev `profiles.yaml` `extra` fields. Local SQLite traffic is displayed separately in the Dashboard.
- **Core Cumulative Totals**: Explicitly scoped as *Since core start* (from Mihomo `/connections` `downloadTotal`/`uploadTotal`), never conflated with today's local totals or provider quota.
- **System Proxy & TUN**: Tri-state (`ON` / `OFF` / `—` unknown); unreadable states are never misreported as `OFF`.
