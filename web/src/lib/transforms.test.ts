import { describe, expect, it } from 'vitest';
import type { DailyMetric } from '../api/types';
import {
  labelTotals,
  ratingSeries,
  storeSplit,
  trendSparkline,
  volumeSeries,
} from './transforms';

function metric(partial: Partial<DailyMetric>): DailyMetric {
  return {
    day: '2026-08-01',
    dimension: 'total',
    label: '',
    review_count: 0,
    avg_rating: 0,
    ...partial,
  };
}

describe('volumeSeries', () => {
  it('sorts ascending by day regardless of arrival order', () => {
    const rows = [
      metric({ day: '2026-08-03', review_count: 3 }),
      metric({ day: '2026-08-01', review_count: 1 }),
      metric({ day: '2026-08-02', review_count: 2 }),
    ];
    expect(volumeSeries(rows).map((p) => p.value)).toEqual([1, 2, 3]);
  });

  it('keeps only the last 14 days', () => {
    const rows = Array.from({ length: 30 }, (_, i) =>
      metric({ day: `2026-08-${String(i + 1).padStart(2, '0')}`, review_count: i }),
    );
    const series = volumeSeries(rows);
    expect(series).toHaveLength(14);
    expect(series[13].value).toBe(29);
  });

  it('ignores rows from other dimensions', () => {
    const rows = [
      metric({ day: '2026-08-01', review_count: 5 }),
      metric({ day: '2026-08-01', dimension: 'theme', label: 'payment', review_count: 99 }),
    ];
    expect(volumeSeries(rows).map((p) => p.value)).toEqual([5]);
  });

  it('returns an empty series for empty input', () => {
    expect(volumeSeries([])).toEqual([]);
  });
});

describe('ratingSeries', () => {
  it('reads avg_rating from the same total rows', () => {
    const rows = [
      metric({ day: '2026-08-02', avg_rating: 4.1 }),
      metric({ day: '2026-08-01', avg_rating: 4.3 }),
    ];
    expect(ratingSeries(rows).map((p) => p.value)).toEqual([4.3, 4.1]);
  });
});

describe('labelTotals', () => {
  it('sums per label across days and sorts descending', () => {
    const rows = [
      metric({ dimension: 'theme', label: 'payment', day: '2026-08-01', review_count: 5 }),
      metric({ dimension: 'theme', label: 'payment', day: '2026-08-02', review_count: 7 }),
      metric({ dimension: 'theme', label: 'search', day: '2026-08-01', review_count: 4 }),
    ];
    expect(labelTotals(rows, 'theme')).toEqual([
      { label: 'payment', count: 12 },
      { label: 'search', count: 4 },
    ]);
  });
});

describe('storeSplit', () => {
  it('converts counts to whole percentages', () => {
    const rows = [
      metric({ dimension: 'store', label: 'google_play', review_count: 58 }),
      metric({ dimension: 'store', label: 'app_store', review_count: 42 }),
    ];
    expect(storeSplit(rows)).toEqual({ google_play: 58, app_store: 42 });
  });

  it('reports zeros rather than dividing by zero', () => {
    expect(storeSplit([])).toEqual({ google_play: 0, app_store: 0 });
  });
});

describe('trendSparkline', () => {
  it('takes the last window_days counts for the matching label', () => {
    const rows = [
      metric({ dimension: 'theme', label: 'payment', day: '2026-08-01', review_count: 1 }),
      metric({ dimension: 'theme', label: 'payment', day: '2026-08-02', review_count: 2 }),
      metric({ dimension: 'theme', label: 'payment', day: '2026-08-03', review_count: 3 }),
      metric({ dimension: 'theme', label: 'search', day: '2026-08-03', review_count: 99 }),
    ];
    expect(trendSparkline(rows, 'payment', 2)).toEqual([2, 3]);
  });

  it('returns an empty array when the label has no rows', () => {
    expect(trendSparkline([], 'payment', 14)).toEqual([]);
  });
});
