import { describe, expect, it } from 'vitest';
import {
  dayGroup,
  provenanceLabel,
  relTime,
  sentiment,
  stars,
  themeLabel,
  formatPct,
} from './format';

const NOW = new Date('2026-08-16T15:00:00Z');

describe('themeLabel', () => {
  it('expands underscores and title-cases each word', () => {
    expect(themeLabel('refund_cancellation')).toBe('Refund Cancellation');
    expect(themeLabel('ui_ux')).toBe('Ui Ux');
    expect(themeLabel('payment')).toBe('Payment');
  });
});

describe('stars', () => {
  it('renders filled and empty glyphs to a total of five', () => {
    expect(stars(5)).toBe('★★★★★');
    expect(stars(3)).toBe('★★★☆☆');
    expect(stars(1)).toBe('★☆☆☆☆');
  });
});

describe('relTime', () => {
  it('labels the last hour as Just now', () => {
    expect(relTime('2026-08-16T14:40:00Z', NOW)).toBe('Just now');
  });

  it('uses hours below a day', () => {
    expect(relTime('2026-08-16T11:00:00Z', NOW)).toBe('4h ago');
  });

  it('uses days at and beyond 24 hours', () => {
    expect(relTime('2026-08-15T15:00:00Z', NOW)).toBe('1d ago');
    expect(relTime('2026-08-09T15:00:00Z', NOW)).toBe('7d ago');
  });
});

describe('dayGroup', () => {
  it('buckets by calendar day, not elapsed hours', () => {
    expect(dayGroup('2026-08-16T01:00:00Z', NOW)).toBe('today');
    expect(dayGroup('2026-08-15T23:00:00Z', NOW)).toBe('yesterday');
    expect(dayGroup('2026-08-01T12:00:00Z', NOW)).toBe('older');
  });
});

describe('sentiment', () => {
  it('derives from rating at the documented thresholds', () => {
    expect(sentiment(1).label).toBe('Negative');
    expect(sentiment(2).label).toBe('Negative');
    expect(sentiment(3).label).toBe('Neutral');
    expect(sentiment(4).label).toBe('Positive');
    expect(sentiment(5).label).toBe('Positive');
  });
});

describe('provenanceLabel', () => {
  it('renders the wire value llm as AI', () => {
    expect(provenanceLabel('llm')).toBe('AI');
    expect(provenanceLabel('human')).toBe('a human');
    expect(provenanceLabel('rule')).toBe('a rule');
    expect(provenanceLabel('')).toBe('nothing yet');
  });
});

describe('formatPct', () => {
  it('always carries an explicit sign', () => {
    expect(formatPct(85)).toBe('+85%');
    expect(formatPct(-64)).toBe('−64%');
    expect(formatPct(0)).toBe('+0%');
  });

  it('rounds to whole percentages', () => {
    expect(formatPct(84.6)).toBe('+85%');
  });
});
