import type { JSX } from "preact";

interface IconProps {
  size?: number;
  className?: string;
  filled?: boolean;
  strokeWidth?: number;
}

const base = (size: number, strokeWidth = 1.75): JSX.SVGAttributes<SVGSVGElement> => ({
  width: size,
  height: size,
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth,
  strokeLinecap: "round",
  strokeLinejoin: "round",
  "aria-hidden": "true",
});

/** Double opposite half-barbed swap arrows for cycling display modes. */
export function IconModeSwitch({ size = 14, className, filled = false, strokeWidth = 2.2 }: IconProps) {
  if (filled) {
    return (
      <svg {...base(size, 0)} stroke="none" fill="currentColor" class={className}>
        <path d="M3 10.5H21.5L13.8 4L15 8.1H3V10.5Z" />
        <path d="M21 13.5H2.5L10.2 20L9 15.9H21V13.5Z" />
      </svg>
    );
  }
  return (
    <svg {...base(size, strokeWidth)} class={className}>
      <path d="M3.5 9.5h17l-5-4.5" />
      <path d="M20.5 14.5h-17l5 4.5" />
    </svg>
  );
}

export function IconLock({ size = 14, className, filled = false, strokeWidth = 2.2 }: IconProps) {
  if (filled) {
    return (
      <svg {...base(size, strokeWidth)} class={className}>
        <path d="M8 11V7a4 4 0 0 1 8 0v4" />
        <path
          fill="currentColor"
          fill-rule="evenodd"
          clip-rule="evenodd"
          stroke="currentColor"
          stroke-width="1.2"
          d="M6.5 11h11A2.5 2.5 0 0 1 20 13.5v5a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 4 18.5v-5A2.5 2.5 0 0 1 6.5 11Zm5.5 3.3a1.7 1.7 0 1 0 0 3.4 1.7 1.7 0 0 0 0-3.4Z"
        />
      </svg>
    );
  }
  return (
    <svg {...base(size, strokeWidth)} class={className}>
      <rect x="4" y="11" width="16" height="10" rx="2.5" />
      <path d="M8 11V7a4 4 0 0 1 8 0v4" />
    </svg>
  );
}

export function IconLockOpen({ size = 14, className, strokeWidth = 2.2 }: IconProps) {
  return (
    <svg {...base(size, strokeWidth)} class={className}>
      <rect x="4" y="11" width="16" height="10" rx="2.5" />
      <path d="M8 11V7a4 4 0 0 1 7.6-1.7" />
    </svg>
  );
}

export function IconPin({ size = 14, className, filled = false, strokeWidth = 2.2 }: IconProps) {
  return (
    <svg {...base(size, strokeWidth)} class={className}>
      <path d="M12 17v5" />
      <path
        fill={filled ? "currentColor" : "none"}
        stroke-width={filled ? 1.7 : strokeWidth}
        d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"
      />
    </svg>
  );
}

export function IconPinOff({ size = 14, className, strokeWidth = 2.2 }: IconProps) {
  return (
    <svg {...base(size, strokeWidth)} class={className}>
      <path d="M12 17v5" />
      <path d="M15 9.34V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H7.89" />
      <path d="m2 2 20 20" />
      <path d="M9 9v1.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h11" />
    </svg>
  );
}

export function IconSettings({ size = 14, className, filled = false, strokeWidth = 2.2 }: IconProps) {
  if (filled) {
    return (
      <svg {...base(size, strokeWidth)} class={className}>
        <path
          fill="currentColor"
          fill-rule="evenodd"
          clip-rule="evenodd"
          stroke="currentColor"
          stroke-width="1.2"
          d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1zM12 8.7a3.3 3.3 0 1 0 0 6.6 3.3 3.3 0 0 0 0-6.6z"
        />
      </svg>
    );
  }
  return (
    <svg {...base(size, strokeWidth)} class={className}>
      <circle cx="12" cy="12" r="3" />
      <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
    </svg>
  );
}

export function IconArrowDown({ size = 12, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <path d="M12 5v14" />
      <path d="m19 12-7 7-7-7" />
    </svg>
  );
}

export function IconArrowUp({ size = 12, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <path d="M12 19V5" />
      <path d="m5 12 7-7 7 7" />
    </svg>
  );
}

export function IconDashboard({ size = 15, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <rect x="3" y="3" width="7" height="9" rx="1.5" />
      <rect x="14" y="3" width="7" height="5" rx="1.5" />
      <rect x="14" y="12" width="7" height="9" rx="1.5" />
      <rect x="3" y="16" width="7" height="5" rx="1.5" />
    </svg>
  );
}

export function IconLayers({ size = 15, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <path d="m12 2 9 5-9 5-9-5 9-5z" />
      <path d="m3 12 9 5 9-5" />
      <path d="m3 17 9 5 9-5" />
    </svg>
  );
}

export function IconGlobe({ size = 15, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <circle cx="12" cy="12" r="9" />
      <path d="M3 12h18" />
      <path d="M12 3a14 14 0 0 1 0 18 14 14 0 0 1 0-18z" />
    </svg>
  );
}

export function IconServer({ size = 15, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <rect x="3" y="4" width="18" height="6" rx="1.5" />
      <rect x="3" y="14" width="18" height="6" rx="1.5" />
      <circle cx="7" cy="7" r="0.8" fill="currentColor" />
      <circle cx="7" cy="17" r="0.8" fill="currentColor" />
    </svg>
  );
}

export function IconCreditCard({ size = 15, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <rect x="2.5" y="5" width="19" height="14" rx="2" />
      <path d="M2.5 10h19" />
    </svg>
  );
}

export function IconActivity({ size = 15, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <polyline points="22 12 18 12 15 20 9 4 6 12 2 12" />
    </svg>
  );
}

export function IconFileText({ size = 15, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
      <polyline points="14 2 14 8 20 8" />
      <line x1="8" y1="13" x2="16" y2="13" />
      <line x1="8" y1="17" x2="13" y2="17" />
    </svg>
  );
}

export function IconRefresh({ size = 14, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" />
      <path d="M3 3v5h5" />
      <path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16" />
      <path d="M16 16h5v5" />
    </svg>
  );
}

export function IconDownload({ size = 14, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
      <polyline points="7 10 12 15 17 10" />
      <line x1="12" y1="15" x2="12" y2="3" />
    </svg>
  );
}

export function IconMonitor({ size = 15, className }: IconProps) {
  return (
    <svg {...base(size)} class={className}>
      <rect x="2" y="3" width="20" height="14" rx="2" />
      <line x1="8" y1="21" x2="16" y2="21" />
      <line x1="12" y1="17" x2="12" y2="21" />
    </svg>
  );
}

export function BrandIcon({ size = 18 }: { size?: number }) {
  return (
    <img
      src="./icon.png"
      alt="Clash Prism"
      width={size}
      height={size}
      draggable={false}
      style={{
        width: `${size}px`,
        height: `${size}px`,
        borderRadius: `${Math.max(4, Math.round(size * 0.24))}px`,
        display: "block",
        flexShrink: 0,
        objectFit: "cover",
      }}
    />
  );
}
