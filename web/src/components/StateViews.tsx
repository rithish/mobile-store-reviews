import styles from './StateViews.module.css';

export function Skeleton({
  width = '100%',
  height = 76,
  radius,
}: {
  width?: string | number;
  height?: string | number;
  radius?: number;
}) {
  return (
    <div className={styles.skeleton} style={{ width, height, borderRadius: radius }} />
  );
}

export function ErrorState({
  title = "Couldn't load this view",
  message = 'Check the connection to your sync source and try again.',
  onRetry,
}: {
  title?: string;
  message?: string;
  onRetry: () => void;
}) {
  return (
    <div className={styles.centered}>
      <div style={{ maxWidth: 340 }}>
        <div className={styles.errorMark}>!</div>
        <div className={styles.errorTitle}>{title}</div>
        <div className={styles.errorBody}>{message}</div>
        <button type="button" className={styles.retry} onClick={onRetry}>
          Retry
        </button>
      </div>
    </div>
  );
}

export function EmptyState({ headline, sub }: { headline: string; sub: string }) {
  return (
    <div className={styles.centered}>
      <div>
        <div className={styles.emptyHeadline}>{headline}</div>
        <div className={styles.emptySub}>{sub}</div>
      </div>
    </div>
  );
}
