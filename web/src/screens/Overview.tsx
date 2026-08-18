import { useMetrics, useOverview, useTrends } from '../api/hooks';
import { BarChart, SeverityPill } from '../components/Primitives';
import { ErrorState, Skeleton } from '../components/StateViews';
import TopBar from '../components/TopBar';
import { formatPct, themeLabel } from '../lib/format';
import { labelTotals, ratingSeries, storeSplit, volumeSeries } from '../lib/transforms';
import styles from './Overview.module.css';

export default function Overview() {
  const overview = useOverview();
  const totals = useMetrics('total');
  const themes = useMetrics('theme');
  const stores = useMetrics('store');
  const spikes = useTrends('active');

  const pending = overview.isPending || totals.isPending || themes.isPending || stores.isPending;
  const failed = overview.isError || totals.isError || themes.isError || stores.isError;

  if (pending) {
    return (
      <>
        <TopBar title="Overview" subtitle="Last 14 days" />
        <div className={styles.page}>
          <div className={styles.kpiGrid}>
            {[1, 2, 3, 4].map((n) => (
              <Skeleton key={n} height={84} radius={12} />
            ))}
          </div>
          <Skeleton height={180} radius={12} />
        </div>
      </>
    );
  }

  if (failed) {
    return (
      <>
        <TopBar title="Overview" subtitle="Last 14 days" />
        <ErrorState
          title="Couldn't load the overview"
          onRetry={() => {
            void overview.refetch();
            void totals.refetch();
            void themes.refetch();
            void stores.refetch();
          }}
        />
      </>
    );
  }

  const metrics = totals.data!.metrics;
  const volume = volumeSeries(metrics);
  const ratings = ratingSeries(metrics);
  const split = storeSplit(stores.data!.metrics);
  const themeMix = labelTotals(themes.data!.metrics, 'theme');
  const maxTheme = Math.max(...themeMix.map((t) => t.count), 1);

  const kpis = [
    { label: 'Total reviews', value: overview.data!.total_reviews.toLocaleString() },
    { label: 'Avg rating', value: overview.data!.avg_rating.toFixed(1) },
    { label: 'Active spikes', value: String(overview.data!.active_spikes) },
    { label: 'Reviews last 7d', value: String(overview.data!.reviews_last_7d) },
  ];

  return (
    <>
      <TopBar title="Overview" subtitle="Last 14 days" />
      <div className={styles.page}>
        <div className={styles.kpiGrid}>
          {kpis.map((k) => (
            <div key={k.label} className={`${styles.card} ${styles.kpiCard}`}>
              <div className={styles.kpiLabel}>{k.label}</div>
              <div className={styles.kpiValue}>{k.value}</div>
            </div>
          ))}
        </div>

        <div className={styles.rowTwoOne}>
          <div className={styles.card}>
            <div className={styles.cardTitle}>
              Volume over time <span className={styles.cardTitleMuted}>· last 14 days</span>
            </div>
            <BarChart
              points={volume}
              color="var(--accent)"
              height={120}
              formatTitle={(p) => `${p.day}: ${p.value} reviews`}
            />
          </div>

          <div className={styles.card}>
            <div className={styles.cardTitle}>Store split</div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
              {[
                { label: 'Google Play', pct: split.google_play, color: 'var(--accent)' },
                { label: 'App Store', pct: split.app_store, color: 'var(--as-fg)' },
              ].map((s) => (
                <div key={s.label}>
                  <div className={styles.barLabel}>
                    <span>{s.label}</span>
                    <span>{s.pct}%</span>
                  </div>
                  <div className={`${styles.track} ${styles.trackLg}`}>
                    <div className={styles.fill} style={{ width: `${s.pct}%`, background: s.color }} />
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className={styles.rowOneOne}>
          <div className={styles.card}>
            <div className={styles.cardTitle}>
              Rating trend <span className={styles.cardTitleMuted}>· last 14 days</span>
            </div>
            <BarChart
              points={ratings}
              color="var(--star)"
              height={90}
              max={5}
              formatTitle={(p) => `${p.day}: ${p.value.toFixed(1)} avg rating`}
            />
          </div>

          <div className={styles.card}>
            <div className={styles.cardTitle}>Theme mix</div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              {themeMix.map((m) => (
                <div key={m.label}>
                  <div className={styles.barLabel}>
                    <span>{themeLabel(m.label)}</span>
                    <span>{m.count}</span>
                  </div>
                  <div className={styles.track}>
                    <div
                      className={styles.fill}
                      style={{
                        width: `${((m.count / maxTheme) * 100).toFixed(0)}%`,
                        background: 'var(--accent)',
                      }}
                    />
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className={styles.card}>
          <div className={styles.cardTitle}>Active spikes</div>
          <div className={styles.spikeStrip}>
            {(spikes.data?.trends ?? []).length === 0 ? (
              <div style={{ fontSize: 12.5, color: 'var(--text-faint)' }}>No active spikes.</div>
            ) : (
              (spikes.data?.trends ?? []).map((t) => (
                <div key={t.id} className={styles.spikeCard}>
                  <div className={styles.spikeHead}>
                    <span className={styles.spikeLabel}>{themeLabel(t.label)}</span>
                    <SeverityPill severity={t.severity} />
                  </div>
                  <div className={styles.spikeValue}>{formatPct(t.pct_change)}</div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </>
  );
}
