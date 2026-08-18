import { useState } from 'react';
import { useMetrics, useTrends } from '../api/hooks';
import type { TrendStatus } from '../api/types';
import { Chip, SeverityPill } from '../components/Primitives';
import { ErrorState, Skeleton } from '../components/StateViews';
import TopBar from '../components/TopBar';
import { formatPct, severityBarColor, themeLabel } from '../lib/format';
import { trendSparkline } from '../lib/transforms';
import styles from './Trends.module.css';

export default function Trends() {
  const [status, setStatus] = useState<TrendStatus>('active');
  const [expandedId, setExpandedId] = useState<number | null>(null);

  const trends = useTrends(status);
  // One metrics query per dimension, shared across every card - never one per card.
  const typeMetrics = useMetrics('type');
  const themeMetrics = useMetrics('theme');

  const rows = trends.data?.trends ?? [];

  return (
    <>
      <TopBar title="Trends" subtitle={`${status} trends`} />
      <div className={styles.page}>
        <div className={styles.toggleRow}>
          <Chip
            label="Active"
            active={status === 'active'}
            onClick={() => {
              setStatus('active');
              setExpandedId(null);
            }}
          />
          <Chip
            label="Resolved"
            active={status === 'resolved'}
            onClick={() => {
              setStatus('resolved');
              setExpandedId(null);
            }}
          />
        </div>

        {trends.isPending ? (
          <div className={styles.list}>
            {[1, 2, 3].map((n) => (
              <Skeleton key={n} height={86} radius={12} />
            ))}
          </div>
        ) : trends.isError ? (
          <ErrorState
            title="Couldn't load trends"
            onRetry={() => {
              void trends.refetch();
            }}
          />
        ) : rows.length === 0 ? (
          <div className={styles.empty}>No {status} trends.</div>
        ) : (
          <div className={styles.list}>
            {rows.map((t) => {
              const source = t.dimension === 'type' ? typeMetrics.data : themeMetrics.data;
              const spark = source ? trendSparkline(source.metrics, t.label, t.window_days) : [];
              const maxSpark = Math.max(...spark, 1);
              const expanded = expandedId === t.id;

              return (
                <button
                  key={t.id}
                  type="button"
                  className={styles.card}
                  aria-expanded={expanded}
                  onClick={() => setExpandedId(expanded ? null : t.id)}
                >
                  <div className={styles.cardHead}>
                    <div>
                      <div className={styles.label}>{themeLabel(t.label)}</div>
                      <div className={styles.sub}>
                        {t.dimension} · first detected {t.first_detected_at.slice(0, 10)} → last seen{' '}
                        {t.last_seen_at.slice(0, 10)}
                      </div>
                    </div>
                    <div className={styles.right}>
                      <div style={{ textAlign: 'right' }}>
                        <div className={styles.pct}>{formatPct(t.pct_change)}</div>
                        <div className={styles.z}>z = {t.z_score.toFixed(1)}</div>
                      </div>
                      <SeverityPill severity={t.severity} />
                    </div>
                  </div>

                  {expanded && (
                    <div className={styles.expansion}>
                      {spark.length === 0 ? (
                        <div style={{ fontSize: 12.5, color: 'var(--text-faint)' }}>
                          No daily metrics available for this label yet.
                        </div>
                      ) : (
                        <div className={styles.spark}>
                          {spark.map((v, i) => (
                            <div
                              key={i}
                              className={styles.sparkBar}
                              style={{
                                background: severityBarColor(t.severity),
                                height: `${((v / maxSpark) * 100).toFixed(0)}%`,
                              }}
                            />
                          ))}
                        </div>
                      )}
                    </div>
                  )}
                </button>
              );
            })}
          </div>
        )}
      </div>
    </>
  );
}
