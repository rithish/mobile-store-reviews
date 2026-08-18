import { useSource, useSyncStatus } from '../api/hooks';
import { StoreBadge } from '../components/Primitives';
import { ErrorState, Skeleton } from '../components/StateViews';
import TopBar from '../components/TopBar';
import { relTime } from '../lib/format';
import styles from './Sources.module.css';

export default function Sources() {
  const source = useSource();
  const sync = useSyncStatus();

  const synced = Boolean(sync.data?.finished_at);
  const syncFailed = synced && sync.data!.status !== 'success';

  return (
    <>
      <TopBar title="Sources" subtitle="Read-only" />
      <div className={styles.page}>
        {source.isPending ? (
          <Skeleton height={280} radius={12} />
        ) : source.isError ? (
          <ErrorState
            title="Couldn't load the tracked app"
            onRetry={() => {
              void source.refetch();
            }}
          />
        ) : (
          <div className={styles.card}>
            <div className={styles.head}>
              <div className={styles.monogram}>
                {source.data!.app_name.charAt(0).toUpperCase() || '?'}
              </div>
              <div>
                <div className={styles.appName}>{source.data!.app_name || 'Unnamed app'}</div>
                <div className={styles.appKind}>Tracked app</div>
              </div>
            </div>

            <div className={styles.rows}>
              <div className={styles.row}>
                <div className={styles.rowLeft}>
                  <StoreBadge store="google_play" />
                  <span className={styles.rowName}>Google Play</span>
                </div>
                <span className={styles.rowValue}>
                  {source.data!.google_play_package || 'Not configured'}
                </span>
              </div>
              <div className={styles.row}>
                <div className={styles.rowLeft}>
                  <StoreBadge store="app_store" />
                  <span className={styles.rowName}>App Store</span>
                </div>
                <span className={styles.rowValue}>
                  {source.data!.app_store_slug || source.data!.app_store_id || 'Not configured'}
                </span>
              </div>
            </div>

            <div className={styles.freshness}>
              <span
                className={styles.dot}
                style={{
                  background: !synced
                    ? 'var(--text-faint)'
                    : syncFailed
                      ? 'var(--sev-high-fg)'
                      : 'var(--ok)',
                }}
              />
              {!synced
                ? 'Never synced'
                : syncFailed
                  ? `Last sync failed ${relTime(sync.data!.finished_at)}`
                  : `Last synced ${relTime(sync.data!.finished_at)}`}
            </div>

            <div className={styles.note}>
              Managed via config.toml — no connect/disconnect controls in v1.
            </div>
          </div>
        )}
      </div>
    </>
  );
}
