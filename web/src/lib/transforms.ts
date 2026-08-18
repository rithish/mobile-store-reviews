import type { DailyMetric } from '../api/types';

export interface SeriesPoint {
  day: string;
  value: number;
}

export interface LabelTotal {
  label: string;
  count: number;
}

export interface StoreSplit {
  google_play: number;
  app_store: number;
}

const CHART_DAYS = 14;

/**
 * ListMetricsDailyFiltered orders day DESC when a limit is supplied, so every
 * transform sorts by day itself rather than trusting arrival order.
 */
function totalRowsAscending(metrics: DailyMetric[]): DailyMetric[] {
  return metrics
    .filter((m) => m.dimension === 'total' && m.label === '')
    .slice()
    .sort((a, b) => a.day.localeCompare(b.day));
}

export function volumeSeries(metrics: DailyMetric[]): SeriesPoint[] {
  return totalRowsAscending(metrics)
    .slice(-CHART_DAYS)
    .map((m) => ({ day: m.day, value: m.review_count }));
}

export function ratingSeries(metrics: DailyMetric[]): SeriesPoint[] {
  return totalRowsAscending(metrics)
    .slice(-CHART_DAYS)
    .map((m) => ({ day: m.day, value: m.avg_rating }));
}

export function labelTotals(metrics: DailyMetric[], dimension: string): LabelTotal[] {
  const sums = new Map<string, number>();
  for (const m of metrics) {
    if (m.dimension !== dimension) continue;
    sums.set(m.label, (sums.get(m.label) ?? 0) + m.review_count);
  }
  return [...sums.entries()]
    .map(([label, count]) => ({ label, count }))
    .sort((a, b) => b.count - a.count);
}

export function storeSplit(metrics: DailyMetric[]): StoreSplit {
  const totals = labelTotals(metrics, 'store');
  const googlePlay = totals.find((t) => t.label === 'google_play')?.count ?? 0;
  const appStore = totals.find((t) => t.label === 'app_store')?.count ?? 0;
  const sum = googlePlay + appStore;
  if (sum === 0) return { google_play: 0, app_store: 0 };
  return {
    google_play: Math.round((googlePlay / sum) * 100),
    app_store: Math.round((appStore / sum) * 100),
  };
}

/**
 * Derives a trend's sparkline: the last windowDays counts for its label.
 *
 * Contract: `metrics` MUST already be scoped to a single dimension by the
 * caller (e.g. via the `dimension` query param on /api/metrics/daily, as
 * useMetrics('type') / useMetrics('theme') do). This filters by label alone,
 * not by (dimension, label), so passing rows spanning multiple dimensions
 * would merge same-named labels across those dimensions.
 */
export function trendSparkline(
  metrics: DailyMetric[],
  label: string,
  windowDays: number,
): number[] {
  return metrics
    .filter((m) => m.label === label)
    .slice()
    .sort((a, b) => a.day.localeCompare(b.day))
    .slice(-windowDays)
    .map((m) => m.review_count);
}
