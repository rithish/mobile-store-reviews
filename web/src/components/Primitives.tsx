import type { Severity, StoreName, TypeSource } from '../api/types';
import {
  provenanceColor,
  provenanceLabel,
  sentiment,
  severityColors,
  stars as starGlyphs,
  storeBadge,
  typeChipColors,
} from '../lib/format';
import type { SeriesPoint } from '../lib/transforms';
import styles from './Primitives.module.css';

export function Chip({
  label,
  active,
  onClick,
}: {
  label: string;
  active: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      aria-pressed={active}
      onClick={onClick}
      className={active ? `${styles.chip} ${styles.chipActive}` : styles.chip}
    >
      {label}
    </button>
  );
}

export function Stars({ rating, size = 12 }: { rating: number; size?: number }) {
  return (
    <span className={styles.stars} style={{ fontSize: size }} aria-label={`${rating} of 5 stars`}>
      {starGlyphs(rating)}
    </span>
  );
}

export function StoreBadge({ store }: { store: StoreName }) {
  const badge = storeBadge(store);
  return (
    <span className={styles.badge} style={{ background: badge.bg, color: badge.fg }}>
      {badge.initials}
    </span>
  );
}

export function TypeChip({ type, large = false }: { type: string; large?: boolean }) {
  const colors = typeChipColors(type);
  return (
    <span
      className={`${styles.pill} ${large ? styles.pillLg : styles.pillSm}`}
      style={{ background: colors.bg, color: colors.fg }}
    >
      {type}
    </span>
  );
}

export function ThemeChip({ label, large = false }: { label: string; large?: boolean }) {
  return (
    <span
      style={{
        fontSize: large ? 12 : 11,
        padding: large ? '4px 10px' : '2px 8px',
        borderRadius: 'var(--radius-chip)',
        background: 'var(--subtle-fill)',
        color: large ? 'var(--text-secondary)' : 'var(--text-tertiary)',
      }}
    >
      {label}
    </span>
  );
}

export function SeverityPill({ severity }: { severity: Severity }) {
  const colors = severityColors(severity);
  return (
    <span
      className={`${styles.pill} ${styles.pillSm}`}
      style={{ background: colors.bg, color: colors.fg }}
    >
      {severity}
    </span>
  );
}

export function SentimentPill({ rating }: { rating: number }) {
  const s = sentiment(rating);
  return (
    <span
      className={styles.pill}
      style={{
        background: s.bg,
        color: s.fg,
        fontSize: 11.5,
        padding: '3px 10px',
        textTransform: 'none',
      }}
    >
      {s.label} · derived from rating
    </span>
  );
}

export function ProvenanceDot({ source }: { source: TypeSource }) {
  return (
    <span
      className={styles.dot}
      style={{ background: provenanceColor(source) }}
      title={`Tagged by ${provenanceLabel(source)}`}
    />
  );
}

export function BarChart({
  points,
  color,
  height,
  max,
  formatTitle,
}: {
  points: SeriesPoint[];
  color: string;
  height: number;
  max?: number;
  formatTitle?: (p: SeriesPoint) => string;
}) {
  const ceiling = max ?? Math.max(...points.map((p) => p.value), 1);
  return (
    <div className={styles.chartRow} style={{ height }}>
      {points.map((p) => (
        <div
          key={p.day}
          className={styles.bar}
          style={{
            background: color,
            height: `${((p.value / ceiling) * 100).toFixed(0)}%`,
          }}
          title={formatTitle ? formatTitle(p) : `${p.day}: ${p.value}`}
        />
      ))}
    </div>
  );
}
