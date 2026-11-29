export interface FormattedRate {
  value: string;
  unit: string;
  full: string;
}

/**
 * Formats a byte-per-second rate cleanly with stable precision to prevent UI jitter.
 */
export function formatSpeed(bytesPerSec: number): FormattedRate {
  const safe = Number.isFinite(bytesPerSec) && bytesPerSec > 0 ? bytesPerSec : 0;
  if (safe < 1024) {
    const val = Math.round(safe).toString();
    return { value: val, unit: "B/s", full: `${val} B/s` };
  }
  const kb = safe / 1024;
  if (kb < 1024) {
    const val = kb >= 100 ? Math.round(kb).toString() : kb >= 10 ? kb.toFixed(1) : kb.toFixed(1);
    return { value: val, unit: "KB/s", full: `${val} KB/s` };
  }
  const mb = kb / 1024;
  if (mb < 1024) {
    const val = mb >= 100 ? mb.toFixed(1) : mb >= 10 ? mb.toFixed(1) : mb.toFixed(2);
    return { value: val, unit: "MB/s", full: `${val} MB/s` };
  }
  const gb = mb / 1024;
  const val = gb >= 10 ? gb.toFixed(1) : gb.toFixed(2);
  return { value: val, unit: "GB/s", full: `${val} GB/s` };
}

/**
 * Formats byte quantities (MB / GB / TB) with consistent units.
 */
export function formatBytes(bytes: number, unknownLabel = "—"): string {
  if (!Number.isFinite(bytes) || bytes < 0) return unknownLabel;
  if (bytes === 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let idx = 0;
  let val = bytes;
  while (val >= 1024 && idx < units.length - 1) {
    val /= 1024;
    idx++;
  }
  if (idx === 0) return `${Math.round(val)} B`;
  if (val >= 100) return `${val.toFixed(0)} ${units[idx]}`;
  if (val >= 10) return `${val.toFixed(1)} ${units[idx]}`;
  return `${val.toFixed(2)} ${units[idx]}`;
}

/**
 * Compact quota formatting e.g. "128 / 500 GB" when both share a unit.
 */
export function formatQuotaPair(used: number, total: number): string {
  if (total <= 0) return formatBytes(used);
  const gb = 1024 ** 3;
  const tb = 1024 ** 4;
  if (total >= tb) {
    return `${(used / tb).toFixed(2)} / ${(total / tb).toFixed(2)} TB`;
  }
  if (total >= gb) {
    const u = used / gb;
    const t = total / gb;
    const uStr = u >= 100 ? u.toFixed(0) : u >= 10 ? u.toFixed(1) : u.toFixed(2);
    const tStr = t >= 100 ? t.toFixed(0) : t.toFixed(1);
    return `${uStr} / ${tStr} GB`;
  }
  return `${formatBytes(used)} / ${formatBytes(total)}`;
}

export function formatLatency(latencyMs: number, available: boolean): string {
  if (!available || !Number.isFinite(latencyMs) || latencyMs <= 0) {
    return "—";
  }
  return `${Math.round(latencyMs)} ms`;
}

export function latencyTone(latencyMs: number, available: boolean): "good" | "warn" | "bad" | "muted" {
  if (!available || latencyMs <= 0) return "muted";
  if (latencyMs < 150) return "good";
  if (latencyMs < 400) return "warn";
  return "bad";
}

export function formatShortTime(unixSec: number): string {
  if (!unixSec) return "—";
  const d = new Date(unixSec * 1000);
  const hh = String(d.getHours()).padStart(2, "0");
  const mm = String(d.getMinutes()).padStart(2, "0");
  const ss = String(d.getSeconds()).padStart(2, "0");
  return `${hh}:${mm}:${ss}`;
}

export function clampPercent(val: number): number {
  if (!Number.isFinite(val) || val < 0) return 0;
  if (val > 100) return 100;
  return val;
}
