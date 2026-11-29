import { useMemo, useRef } from "preact/hooks";
import type { TrafficPoint } from "../mygo";
import { formatSpeed } from "../utils/format";
import { createChartScaleState, stepChartScale, type ChartScaleState } from "../utils/chartScale";

interface TrafficChartProps {
  history: TrafficPoint[];
  windowSeconds: number;
  paused?: boolean;
  height?: number;
  ariaLabel?: string;
}

/**
 * Lightweight zero-dependency dual-curve SVG traffic chart (download + upload).
 * Stabilized Y-axis (instant spike expansion + delayed smooth decay) with an
 * explicit ceiling badge so users can distinguish speed changes from scale changes.
 */
export function TrafficChart({
  history,
  windowSeconds,
  paused = false,
  height = 72,
  ariaLabel = "Real-time traffic chart",
}: TrafficChartProps) {
  const width = 320;
  const padTop = 6;
  const padBottom = 4;
  const plotH = height - padTop - padBottom;

  const scaleRef = useRef<ChartScaleState>(createChartScaleState(0));
  const lastSampleKeyRef = useRef<string>("");

  const geometry = useMemo(() => {
    const slots = Math.max(10, windowSeconds || 60);
    const pts: TrafficPoint[] = [];
    const padCount = Math.max(0, slots - history.length);
    for (let i = 0; i < padCount; i++) {
      pts.push({ ts: 0, down: 0, up: 0, valid: false });
    }
    const tail = history.slice(-slots);
    for (const p of tail) {
      pts.push(p);
    }

    let windowPeak = 0;
    for (const p of pts) {
      if (p.valid) {
        if (p.down > windowPeak) windowPeak = p.down;
        if (p.up > windowPeak) windowPeak = p.up;
      }
    }

    const lastPt = tail[tail.length - 1];
    const sampleKey = `${slots}:${tail.length}:${lastPt?.ts ?? 0}:${lastPt?.down ?? 0}:${lastPt?.up ?? 0}`;
    if (sampleKey !== lastSampleKeyRef.current) {
      lastSampleKeyRef.current = sampleKey;
      scaleRef.current = stepChartScale(scaleRef.current, windowPeak);
    }
    const ceiling = scaleRef.current.ceiling;

    const xOf = (idx: number) => (idx / (pts.length - 1)) * width;
    const yOf = (val: number) => padTop + plotH - Math.min(1, Math.max(0, val / ceiling)) * plotH;

    const buildPaths = (pick: (p: TrafficPoint) => number) => {
      const lineParts: string[] = [];
      const areaParts: string[] = [];
      let segStart = -1;

      const flush = (endIdx: number) => {
        if (segStart < 0 || endIdx < segStart) return;
        let line = "";
        for (let i = segStart; i <= endIdx; i++) {
          const x = xOf(i).toFixed(1);
          const y = yOf(pick(pts[i])).toFixed(1);
          line += i === segStart ? `M ${x} ${y}` : ` L ${x} ${y}`;
        }
        lineParts.push(line);
        const firstX = xOf(segStart).toFixed(1);
        const lastX = xOf(endIdx).toFixed(1);
        const baseY = (padTop + plotH).toFixed(1);
        areaParts.push(`${line} L ${lastX} ${baseY} L ${firstX} ${baseY} Z`);
        segStart = -1;
      };

      for (let i = 0; i < pts.length; i++) {
        if (pts[i].valid) {
          if (segStart < 0) segStart = i;
        } else {
          flush(i - 1);
        }
      }
      flush(pts.length - 1);

      return {
        line: lineParts.join(" "),
        area: areaParts.join(" "),
      };
    };

    const down = buildPaths((p) => p.down);
    const up = buildPaths((p) => p.up);
    const hasValid = pts.some((p) => p.valid);

    return {
      down,
      up,
      hasValid,
      ceilingLabel: formatSpeed(ceiling).full,
    };
  }, [history, windowSeconds, plotH]);

  if (paused) {
    return <div class="cp-chart-wrap" />;
  }

  return (
    <div class="cp-chart-wrap">
      <span class="cp-chart-ceiling tabular-nums" aria-hidden="true">
        {geometry.ceilingLabel}
      </span>
      <svg
        class="cp-chart-svg"
        viewBox={`0 0 ${width} ${height}`}
        preserveAspectRatio="none"
        role="img"
        aria-label={ariaLabel}
      >
        <defs>
          <linearGradient id="cpDownGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="var(--cp-traffic-down)" stop-opacity="0.28" />
            <stop offset="100%" stop-color="var(--cp-traffic-down)" stop-opacity="0.01" />
          </linearGradient>
          <linearGradient id="cpUpGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="var(--cp-traffic-up)" stop-opacity="0.22" />
            <stop offset="100%" stop-color="var(--cp-traffic-up)" stop-opacity="0.01" />
          </linearGradient>
        </defs>

        {/* Subtle dashed horizontal reference grid */}
        {[0.2, 0.5, 0.8, 1.0].map((ratio) => {
          const y = (padTop + plotH * ratio).toFixed(1);
          return (
            <line
              key={ratio}
              x1="0"
              y1={y}
              x2={width}
              y2={y}
              stroke="var(--cp-chart-grid)"
              stroke-width="1"
              stroke-dasharray="2.5 3.5"
            />
          );
        })}

        {geometry.hasValid && (
          <>
            {geometry.down.area && <path d={geometry.down.area} fill="url(#cpDownGrad)" />}
            {geometry.up.area && <path d={geometry.up.area} fill="url(#cpUpGrad)" />}
            {geometry.up.line && (
              <path
                d={geometry.up.line}
                fill="none"
                stroke="var(--cp-traffic-up)"
                stroke-width="1.5"
                stroke-linejoin="round"
                stroke-linecap="round"
              />
            )}
            {geometry.down.line && (
              <path
                d={geometry.down.line}
                fill="none"
                stroke="var(--cp-traffic-down)"
                stroke-width="1.75"
                stroke-linejoin="round"
                stroke-linecap="round"
              />
            )}
          </>
        )}
      </svg>
    </div>
  );
}
