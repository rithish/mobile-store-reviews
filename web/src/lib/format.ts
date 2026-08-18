import type { Severity, StoreName, TypeSource } from '../api/types';

export function capitalize(word: string): string {
  return word.length === 0 ? word : word[0].toUpperCase() + word.slice(1);
}

export function themeLabel(theme: string): string {
  return theme.split('_').map(capitalize).join(' ');
}

export function stars(rating: number): string {
  const filled = Math.max(0, Math.min(5, Math.round(rating)));
  return '★'.repeat(filled) + '☆'.repeat(5 - filled);
}

export function relTime(iso: string, now: Date = new Date()): string {
  const hours = Math.round((now.getTime() - new Date(iso).getTime()) / 3_600_000);
  if (hours < 1) return 'Just now';
  if (hours < 24) return `${hours}h ago`;
  return `${Math.round(hours / 24)}d ago`;
}

export type DayGroup = 'today' | 'yesterday' | 'older';

export function dayGroup(iso: string, now: Date = new Date()): DayGroup {
  const startOfDay = (d: Date) => Date.UTC(d.getUTCFullYear(), d.getUTCMonth(), d.getUTCDate());
  const days = Math.round((startOfDay(now) - startOfDay(new Date(iso))) / 86_400_000);
  if (days <= 0) return 'today';
  if (days === 1) return 'yesterday';
  return 'older';
}

export interface Swatch {
  label: string;
  fg: string;
  bg: string;
}

export function sentiment(rating: number): Swatch {
  if (rating <= 2) return { label: 'Negative', fg: 'var(--sent-neg-fg)', bg: 'var(--sent-neg-bg)' };
  if (rating === 3) return { label: 'Neutral', fg: 'var(--sent-neu-fg)', bg: 'var(--sent-neu-bg)' };
  return { label: 'Positive', fg: 'var(--sent-pos-fg)', bg: 'var(--sent-pos-bg)' };
}

const TYPE_COLORS: Record<string, { fg: string; bg: string }> = {
  bug: { fg: 'var(--sev-high-fg)', bg: 'var(--sev-high-bg)' },
  feature: { fg: 'var(--accent)', bg: 'rgba(15, 118, 110, 0.09)' },
  issue: { fg: 'var(--sev-med-fg)', bg: 'var(--sev-med-bg)' },
  other: { fg: 'var(--sev-low-fg)', bg: 'var(--sev-low-bg)' },
};

export function typeChipColors(type: string) {
  return TYPE_COLORS[type] ?? TYPE_COLORS.other;
}

const SEVERITY_COLORS: Record<Severity, { fg: string; bg: string }> = {
  low: { fg: 'var(--sev-low-fg)', bg: 'var(--sev-low-bg)' },
  medium: { fg: 'var(--sev-med-fg)', bg: 'var(--sev-med-bg)' },
  high: { fg: 'var(--sev-high-fg)', bg: 'var(--sev-high-bg)' },
};

export function severityColors(severity: Severity) {
  return SEVERITY_COLORS[severity] ?? SEVERITY_COLORS.low;
}

/** Severity colour as a literal hex, for inline sparkline bar fills. */
export function severityBarColor(severity: Severity): string {
  if (severity === 'high') return '#BE123C';
  if (severity === 'medium') return '#B45309';
  return '#6B6B65';
}

export function storeBadge(store: StoreName): { initials: string; fg: string; bg: string } {
  if (store === 'google_play') {
    return { initials: 'GP', fg: 'var(--gp-fg)', bg: 'var(--gp-bg)' };
  }
  return { initials: 'AS', fg: 'var(--as-fg)', bg: 'var(--as-bg)' };
}

export function storeLabel(store: StoreName): string {
  return store === 'google_play' ? 'Google Play' : 'App Store';
}

/** Renders the wire value `llm` as "AI"; the wire value itself is never rewritten. */
export function provenanceLabel(source: TypeSource): string {
  switch (source) {
    case 'human':
      return 'a human';
    case 'llm':
      return 'AI';
    case 'rule':
      return 'a rule';
    default:
      return 'nothing yet';
  }
}

export function provenanceColor(source: TypeSource): string {
  switch (source) {
    case 'human':
      return 'var(--accent)';
    case 'llm':
      return '#9A9A92';
    default:
      return '#C7C7C0';
  }
}

export function formatPct(pct: number): string {
  const rounded = Math.round(pct);
  // U+2212 MINUS SIGN, matching the design's typography.
  return rounded < 0 ? `−${Math.abs(rounded)}%` : `+${rounded}%`;
}
