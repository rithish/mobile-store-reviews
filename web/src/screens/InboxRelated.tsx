import type { Review } from '../api/types';
import { Stars, StoreBadge } from '../components/Primitives';
import styles from './Inbox.module.css';

const MAX_RELATED = 5;

/**
 * Related reviews are computed over the loaded page rather than queried.
 * This is explicitly a "related" affordance, not a filter, so an incomplete
 * set is acceptable where it would be a correctness bug in the list itself.
 */
export function relatedTo(reviews: Review[], selected: Review): Review[] {
  return reviews
    .filter(
      (r) =>
        r.id !== selected.id &&
        (r.type === selected.type || r.themes.some((t) => selected.themes.includes(t))),
    )
    .slice(0, MAX_RELATED);
}

export default function InboxRelated({
  reviews,
  selected,
  onSelect,
}: {
  reviews: Review[];
  selected: Review | null;
  onSelect: (id: number) => void;
}) {
  const related = selected ? relatedTo(reviews, selected) : [];

  return (
    <div className={styles.relatedPane}>
      <div style={{ padding: '16px 20px 8px' }}>
        <div
          style={{
            fontSize: 12,
            fontWeight: 700,
            letterSpacing: '0.04em',
            textTransform: 'uppercase',
            color: 'var(--text-faint)',
            marginBottom: 2,
          }}
        >
          Related reviews
        </div>
        <div style={{ fontSize: 11.5, color: 'var(--text-faint)' }}>
          Same theme or type as the selected review
        </div>
      </div>

      {related.length === 0 ? (
        <div style={{ padding: '24px 20px', fontSize: 12.5, color: 'var(--text-faint)' }}>
          No related reviews found.
        </div>
      ) : (
        <div style={{ padding: '4px 12px 16px', display: 'flex', flexDirection: 'column', gap: 8 }}>
          {related.map((r) => (
            <button
              key={r.id}
              type="button"
              onClick={() => onSelect(r.id)}
              className={styles.relatedCard}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 4 }}>
                <StoreBadge store={r.store} />
                <Stars rating={r.rating} size={11} />
              </div>
              <div style={{ fontSize: 12.5, fontWeight: 600, marginBottom: 3 }}>{r.title}</div>
              <div
                style={{
                  fontSize: 11.5,
                  color: 'var(--text-muted)',
                  lineHeight: 1.4,
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                {r.body}
              </div>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
