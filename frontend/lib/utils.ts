import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatRelativeTime(iso?: string | null): string {
  if (!iso) return "-";
  const date = new Date(iso);
  const diffMs = Date.now() - date.getTime();
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60));
  if (diffHours < 1) return "刚刚";
  if (diffHours < 24) return `${diffHours} 小时前`;
  const diffDays = Math.floor(diffHours / 24);
  if (diffDays === 1) return "昨天";
  if (diffDays < 7) return `${diffDays} 天前`;
  return date.toLocaleDateString("zh-CN");
}

export function formatDateTime(iso?: string | null): string {
  if (!iso) return "-";
  return new Date(iso).toLocaleString("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function formatDate(iso?: string | null): string {
  if (!iso) return "-";
  return new Date(iso).toLocaleDateString("zh-CN");
}

/** Parse agency fee rate input (e.g. "5%", "5", "0.05") to decimal fraction. */
export function parseAgencyFeeRate(input: string): number | undefined {
  const s = input.trim();
  if (!s) return undefined;
  const hasPercent = s.endsWith("%");
  const numStr = hasPercent ? s.slice(0, -1).trim() : s;
  const num = Number.parseFloat(numStr);
  if (Number.isNaN(num) || num < 0) return undefined;
  if (hasPercent || num > 1) return num / 100;
  return num;
}

/** Format stored decimal rate (0.05) as percentage text (5%). */
export function formatAgencyFeeRate(rate?: number | null): string {
  if (rate == null) return "-";
  const pct = rate * 100;
  const text = Number.isInteger(pct) ? String(pct) : pct.toFixed(2).replace(/\.?0+$/, "");
  return `${text}%`;
}
