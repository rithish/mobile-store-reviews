import { useEffect, useState } from 'react';
import { useLabels, useReviews } from '../api/hooks';
import TopBar from '../components/TopBar';
import { Chip } from '../components/Primitives';
import { EmptyState, ErrorState, Skeleton } from '../components/StateViews';
import { capitalize, themeLabel } from '../lib/format';
import InboxDetail from './InboxDetail';
import InboxList from './InboxList';
import InboxRelated from './InboxRelated';
import styles from './Inbox.module.css';

const PAGE_SIZE = 10;

const STORE_OPTIONS = [
  { key: '', label: 'All sources' },
  { key: 'google_play', label: 'Google Play' },
  { key: 'app_store', label: 'App Store' },
];

export default function Inbox() {
  const [store, setStore] = useState('');
  const [type, setType] = useState('');
  const [themes, setThemes] = useState<string[]>([]);
  const [page, setPage] = useState(0);
  const [selectedId, setSelectedId] = useState<number | null>(null);

  const labels = useLabels();
  const query = { store, type, themes, limit: PAGE_SIZE, offset: page * PAGE_SIZE };
  const reviews = useReviews(query);

  // Any filter change resets paging to the first page.
  function setFilter(apply: () => void) {
    apply();
    setPage(0);
  }

  function toggleTheme(theme: string) {
    setFilter(() =>
      setThemes((current) =>
        current.includes(theme) ? current.filter((t) => t !== theme) : [...current, theme],
      ),
    );
  }

  const rows = reviews.data?.reviews ?? [];
  const total = reviews.data?.total ?? 0;

  // Keep a valid selection as the page changes underneath it.
  useEffect(() => {
    if (rows.length === 0) {
      setSelectedId(null);
    } else if (selectedId === null || !rows.some((r) => r.id === selectedId)) {
      setSelectedId(rows[0].id);
    }
  }, [rows, selectedId]);

  const selected = rows.find((r) => r.id === selectedId) ?? null;

  const activeFilterCount = (store ? 1 : 0) + (type ? 1 : 0) + themes.length;
  const subtitle =
    activeFilterCount === 0
      ? 'All sources · All types'
      : `${activeFilterCount} filter${activeFilterCount > 1 ? 's' : ''} applied`;

  const start = page * PAGE_SIZE;
  const pagingLabel =
    total === 0 ? 'Showing 0 of 0' : `Showing ${start + 1}–${Math.min(start + PAGE_SIZE, total)} of ${total}`;

  return (
    <>
      <TopBar title="Inbox" subtitle={subtitle} />

      {reviews.isPending ? (
        <div className={styles.panes}>
          <div className={styles.listPane}>
            <div className={styles.skeletonStack}>
              {[1, 2, 3, 4, 5, 6].map((n) => (
                <Skeleton key={n} height={76} />
              ))}
            </div>
          </div>
          <div className={styles.detailPane} style={{ padding: 32 }}>
            <Skeleton width="60%" height={22} radius={6} />
          </div>
        </div>
      ) : reviews.isError ? (
        <ErrorState
          title="Couldn't load reviews"
          onRetry={() => {
            void reviews.refetch();
          }}
        />
      ) : (
        <div className={styles.panes}>
          <div className={styles.listPane}>
            <div className={styles.filters}>
              <div className={styles.filterRow}>
                {STORE_OPTIONS.map((o) => (
                  <Chip
                    key={o.key || 'all'}
                    label={o.label}
                    active={store === o.key}
                    onClick={() => setFilter(() => setStore(o.key))}
                  />
                ))}
              </div>
              <div className={styles.filterRow}>
                <Chip label="All types" active={type === ''} onClick={() => setFilter(() => setType(''))} />
                {(labels.data?.types ?? []).map((t) => (
                  <Chip
                    key={t}
                    label={capitalize(t)}
                    active={type === t}
                    onClick={() => setFilter(() => setType(t))}
                  />
                ))}
              </div>
              <div className={styles.filterRow}>
                {(labels.data?.themes ?? []).map((t) => (
                  <Chip
                    key={t}
                    label={themeLabel(t)}
                    active={themes.includes(t)}
                    onClick={() => toggleTheme(t)}
                  />
                ))}
              </div>
            </div>

            {rows.length > 0 ? (
              <InboxList reviews={rows} selectedId={selectedId} onSelect={setSelectedId} />
            ) : activeFilterCount > 0 ? (
              <EmptyState
                headline="No reviews match these filters"
                sub="Try clearing a filter."
              />
            ) : (
              <EmptyState headline="No reviews yet" sub="Run a sync to pull in new reviews." />
            )}

            <div className={styles.footer}>
              <span>{pagingLabel}</span>
              <div style={{ display: 'flex', gap: 6 }}>
                <button
                  type="button"
                  className={styles.pageBtn}
                  disabled={page === 0}
                  onClick={() => setPage((p) => Math.max(0, p - 1))}
                >
                  Prev
                </button>
                <button
                  type="button"
                  className={styles.pageBtn}
                  disabled={start + PAGE_SIZE >= total}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Next
                </button>
              </div>
            </div>
          </div>

          <div className={styles.detailPane}>
            {selected ? (
              <InboxDetail review={selected} />
            ) : (
              <div className={styles.placeholder}>Select a review from the list</div>
            )}
          </div>

          <InboxRelated reviews={rows} selected={selected} onSelect={setSelectedId} />
        </div>
      )}
    </>
  );
}
