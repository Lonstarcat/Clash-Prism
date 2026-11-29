import { clampPercent } from "../utils/format";

interface SubscriptionProgressProps {
  percent: number; // -1 when unknown or unlimited
  overQuota?: boolean;
  height?: number;
}

/**
 * Unified Mode-C prismatic gradient progress bar used across Compact, Full, and Dashboard.
 */
export function SubscriptionProgress({
  percent,
  overQuota = false,
  height = 5,
}: SubscriptionProgressProps) {
  const known = Number.isFinite(percent) && percent >= 0;
  const widthPct = known ? clampPercent(percent) : 0;

  return (
    <div
      class={`cp-progress-track ${overQuota ? "is-over" : ""}`}
      style={{ height: `${height}px` }}
      role="progressbar"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={known ? Math.round(widthPct) : undefined}
    >
      <div
        class={`cp-progress-fill ${overQuota ? "is-over" : ""}`}
        style={{ width: `${known ? Math.max(widthPct, widthPct > 0 ? 2 : 0) : 0}%` }}
      />
    </div>
  );
}
