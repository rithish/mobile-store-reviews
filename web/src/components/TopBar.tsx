import { useSyncStatus } from '../api/hooks';
import { relTime } from '../lib/format';
import styles from './TopBar.module.css';

export default function TopBar({ title, subtitle }: { title: string; subtitle: string }) {
  const { data } = useSyncStatus();

  const synced = Boolean(data?.finished_at);
  const failed = synced && data!.status !== 'success';
  const dotColor = !synced ? 'var(--text-faint)' : failed ? 'var(--sev-high-fg)' : 'var(--ok)';
  const syncText = !synced
    ? 'Never synced'
    : failed
      ? `Last sync failed ${relTime(data!.finished_at)}`
      : `Synced ${relTime(data!.finished_at)}`;

  return (
    <header className={styles.bar}>
      <div className={styles.titles}>
        <span className={styles.title}>{title}</span>
        <span className={styles.subtitle}>{subtitle}</span>
      </div>
      <div className={styles.sync}>
        <span className={styles.dot} style={{ background: dotColor }} />
        {syncText}
      </div>
    </header>
  );
}
