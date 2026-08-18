import type { Review } from '../api/types';
import { ProvenanceDot, Stars, StoreBadge, ThemeChip, TypeChip } from '../components/Primitives';
import { dayGroup, relTime, themeLabel, type DayGroup } from '../lib/format';
import styles from './Inbox.module.css';

const GROUP_HEADINGS: Record<DayGroup, string> = {
  today: 'Today',
  yesterday: 'Yesterday',
  older: 'Older',
};

function Row({
  review,
  selected,
  onSelect,
}: {
  review: Review;
  selected: boolean;
  onSelect: (id: number) => void;
}) {
  const shown = review.themes.slice(0, 2).map(themeLabel);
  const overflow = review.themes.length - 2;

  return (
    <button
      type="button"
      onClick={() => onSelect(review.id)}
      className={selected ? `${styles.row} ${styles.rowSelected}` : styles.row}
    >
      <div className={styles.rowTop}>
        <StoreBadge store={review.store} />
        <Stars rating={review.rating} />
        <span className={styles.rowTime}>{relTime(review.created_at)}</span>
      </div>
      <div className={styles.rowTitle}>{review.title}</div>
      <div className={styles.rowSnippet}>{review.body}</div>
      <div className={styles.rowTags}>
        <TypeChip type={review.type} />
        {shown.map((t) => (
          <ThemeChip key={t} label={t} />
        ))}
        {overflow > 0 && <ThemeChip label={`+${overflow}`} />}
        <ProvenanceDot source={review.type_source} />
      </div>
    </button>
  );
}

export default function InboxList({
  reviews,
  selectedId,
  onSelect,
}: {
  reviews: Review[];
  selectedId: number | null;
  onSelect: (id: number) => void;
}) {
  const groups: DayGroup[] = ['today', 'yesterday', 'older'];

  return (
    <div className={styles.scroller}>
      {groups.map((group) => {
        const inGroup = reviews.filter((r) => dayGroup(r.created_at) === group);
        if (inGroup.length === 0) return null;
        return (
          <section key={group}>
            <div className={styles.groupHeading}>{GROUP_HEADINGS[group]}</div>
            {inGroup.map((review) => (
              <Row
                key={review.id}
                review={review}
                selected={review.id === selectedId}
                onSelect={onSelect}
              />
            ))}
          </section>
        );
      })}
    </div>
  );
}
