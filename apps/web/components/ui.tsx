"use client";

import clsx from "clsx";
import type { ButtonHTMLAttributes, ReactNode } from "react";

/**
 * UI primitives. Every interactive element honors the house contract:
 * instant press feedback (scale 0.97), strong ease-out curves, hover only
 * on precise pointers, transitions on exact properties — never `all`.
 */

type ButtonVariant = "primary" | "yes" | "no" | "outline" | "ghost";

export function Button({
  variant = "primary",
  size = "md",
  className,
  disabled,
  children,
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: ButtonVariant; size?: "sm" | "md" | "lg" }) {
  return (
    <button
      className={clsx(
        "pressable inline-flex items-center justify-center gap-1.5 rounded-md font-medium whitespace-nowrap select-none",
        size === "sm" && "h-8 px-3 text-[13px]",
        size === "md" && "h-9.5 px-4 text-sm",
        size === "lg" && "h-11 px-5 text-[15px]",
        variant === "primary" && "bg-accent text-white hover:bg-accent-hover",
        variant === "yes" && "bg-yes text-[#06281e] hover:brightness-110",
        variant === "no" && "bg-no text-[#2b0c0e] hover:brightness-110",
        variant === "outline" && "border border-line-strong bg-transparent text-ink hover:bg-hover",
        variant === "ghost" && "bg-transparent text-ink-2 hover:bg-hover hover:text-ink",
        disabled && "pointer-events-none opacity-40",
        className,
      )}
      disabled={disabled}
      {...rest}
    >
      {children}
    </button>
  );
}

export function Badge({
  tone = "neutral",
  className,
  children,
}: {
  tone?: "neutral" | "yes" | "no" | "accent" | "warn";
  className?: string;
  children: ReactNode;
}) {
  return (
    <span
      className={clsx(
        "inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium tracking-wide uppercase",
        tone === "neutral" && "border-line bg-overlay text-ink-2",
        tone === "yes" && "border-yes/25 bg-yes/10 text-yes",
        tone === "no" && "border-no/25 bg-no/10 text-no",
        tone === "accent" && "border-accent/30 bg-accent-soft text-accent-hover",
        tone === "warn" && "border-warn/25 bg-warn/10 text-warn",
        className,
      )}
    >
      {children}
    </span>
  );
}

export function Skeleton({ className }: { className?: string }) {
  return <div className={clsx("animate-pulse rounded-md bg-overlay", className)} />;
}

/**
 * Segmented control with a sliding indicator. The indicator is one absolutely
 * positioned element that retargets its transform — interruptible mid-animation,
 * which keyframed or re-mounted alternatives are not.
 */
export function SegmentedControl<T extends string>({
  options,
  value,
  onChange,
  className,
  label,
  tone,
}: {
  options: Array<{ value: T; label: ReactNode }>;
  value: T;
  onChange: (v: T) => void;
  className?: string;
  label?: string;
  tone?: (v: T) => "yes" | "no" | "neutral";
}) {
  const index = Math.max(
    options.findIndex((o) => o.value === value),
    0,
  );
  const t = tone?.(value) ?? "neutral";
  return (
    <div role="group" aria-label={label} className={clsx("relative grid auto-cols-fr grid-flow-col rounded-lg border border-line bg-base p-0.5", className)}>
      <div
        aria-hidden
        className={clsx(
          "absolute inset-y-0.5 rounded-[7px] transition-transform duration-200 [transition-timing-function:var(--ease-out-strong)] motion-reduce:transition-none",
          t === "yes" && "bg-yes/15",
          t === "no" && "bg-no/15",
          t === "neutral" && "bg-overlay",
        )}
        style={{
          width: `calc((100% - 4px) / ${options.length})`,
          left: "2px",
          transform: `translateX(${index * 100}%)`,
        }}
      />
      {options.map((o) => {
        const active = o.value === value;
        const ot = tone?.(o.value) ?? "neutral";
        return (
          <button
            key={o.value}
            type="button"
            aria-pressed={active}
            onClick={() => onChange(o.value)}
            className={clsx(
              "relative z-10 h-8 rounded-[7px] text-[13px] font-medium transition-colors duration-150",
              active
                ? ot === "yes"
                  ? "text-yes"
                  : ot === "no"
                    ? "text-no"
                    : "text-ink"
                : "text-ink-3 hover:text-ink-2",
            )}
          >
            {o.label}
          </button>
        );
      })}
    </div>
  );
}

export function Spinner({ className }: { className?: string }) {
  return (
    <svg className={clsx("h-4 w-4 animate-spin", className)} viewBox="0 0 16 16" fill="none" aria-label="loading">
      <circle cx="8" cy="8" r="6.5" stroke="currentColor" strokeOpacity="0.25" strokeWidth="2" />
      <path
        d="M14.5 8a6.5 6.5 0 0 0-6.5-6.5"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
    </svg>
  );
}
