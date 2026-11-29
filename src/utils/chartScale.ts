const KB = 1024;
const MB = 1024 * KB;
const GB = 1024 * MB;

export const MIN_CHART_CEILING = 64 * KB;

export interface ChartScaleState {
  ceiling: number;
  lowTicks: number;
  initialized: boolean;
}

export interface ChartScaleOptions {
  /** Number of consecutive low-utilization samples before smoothing down. */
  holdTicks?: number;
  /** Fraction of current ceiling below which the window is considered under-utilized. */
  shrinkRatio?: number;
  /** Smoothing factor per decay tick toward the target ceiling (0..1). */
  decayAlpha?: number;
}

/**
 * Rounds a raw bytes/sec value up to a clean human-readable ceiling
 * (64 KB/s, 128 KB/s, 256 KB/s, 512 KB/s, 1 MB/s, 2 MB/s, 5 MB/s, 10 MB/s, ...).
 */
export function niceAxisCeiling(rawBytesPerSec: number): number {
  if (!Number.isFinite(rawBytesPerSec) || rawBytesPerSec <= MIN_CHART_CEILING) {
    return MIN_CHART_CEILING;
  }

  // Binary sub-megabyte steps match network display units cleanly.
  if (rawBytesPerSec < MB) {
    const kbSteps = [64, 128, 256, 512, 1024];
    for (const kb of kbSteps) {
      if (rawBytesPerSec <= kb * KB) {
        return kb * KB;
      }
    }
    return MB;
  }

  const unit = rawBytesPerSec >= GB ? GB : MB;
  const scaled = rawBytesPerSec / unit;
  const exp = Math.pow(10, Math.floor(Math.log10(scaled)));
  const norm = scaled / exp;

  let mult = 10;
  if (norm <= 1) mult = 1;
  else if (norm <= 1.5) mult = 1.5;
  else if (norm <= 2) mult = 2;
  else if (norm <= 2.5) mult = 2.5;
  else if (norm <= 5) mult = 5;
  else if (norm <= 7.5) mult = 7.5;

  return Math.round(mult * exp * unit);
}

export function createChartScaleState(initialPeak = 0): ChartScaleState {
  const needed = niceAxisCeiling(initialPeak * 1.12);
  return {
    ceiling: needed,
    lowTicks: 0,
    initialized: initialPeak > 0,
  };
}

/**
 * Stabilizes the chart Y-axis ceiling:
 * - Expands immediately when a new spike arrives so peaks are never clipped.
 * - Holds the ceiling steady across `holdTicks` consecutive low samples when an
 *   old spike exits the window, then smoothly decays toward the new nice ceiling.
 */
export function stepChartScale(
  prev: ChartScaleState,
  windowPeak: number,
  opts: ChartScaleOptions = {}
): ChartScaleState {
  const holdTicks = opts.holdTicks ?? 5;
  const shrinkRatio = opts.shrinkRatio ?? 0.72;
  const decayAlpha = opts.decayAlpha ?? 0.22;

  const needed = niceAxisCeiling(Math.max(0, windowPeak) * 1.12);

  if (!prev.initialized) {
    return {
      ceiling: needed,
      lowTicks: 0,
      initialized: true,
    };
  }

  // Immediate upward expansion for new traffic spikes.
  if (needed > prev.ceiling) {
    return {
      ceiling: needed,
      lowTicks: 0,
      initialized: true,
    };
  }

  // Once a decay cycle is already underway, continue smoothing cleanly down to `needed`.
  // Otherwise only start counting down when demand stays clearly below the current ceiling.
  const decaying = prev.lowTicks >= holdTicks && needed < prev.ceiling;
  const underUtilized = needed < prev.ceiling * shrinkRatio;

  if (decaying || underUtilized) {
    const nextLowTicks = prev.lowTicks + 1;
    if (nextLowTicks < holdTicks) {
      return {
        ceiling: prev.ceiling,
        lowTicks: nextLowTicks,
        initialized: true,
      };
    }

    const blended = prev.ceiling + (needed - prev.ceiling) * decayAlpha;
    if (Math.abs(blended - needed) / Math.max(needed, 1) <= 0.04 || blended <= needed) {
      return {
        ceiling: needed,
        lowTicks: 0,
        initialized: true,
      };
    }
    return {
      ceiling: blended,
      lowTicks: nextLowTicks,
      initialized: true,
    };
  }

  return {
    ceiling: prev.ceiling,
    lowTicks: 0,
    initialized: true,
  };
}
