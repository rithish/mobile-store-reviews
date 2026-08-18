import { useEffect, useState } from 'react';
import { useCorrectTags, useLabels } from '../api/hooks';
import type { Review } from '../api/types';
import { Chip, SentimentPill, Stars, ThemeChip, TypeChip } from '../components/Primitives';
import { capitalize, provenanceLabel, storeLabel, themeLabel } from '../lib/format';
import styles from './InboxDetail.module.css';

export default function InboxDetail({ review }: { review: Review }) {
  const labels = useLabels();
  const correct = useCorrectTags();

  const [editing, setEditing] = useState(false);
  const [draftType, setDraftType] = useState(review.type as string);
  const [draftThemes, setDraftThemes] = useState<string[]>(review.themes);

  // Selecting a different review always leaves the editor.
  useEffect(() => {
    setEditing(false);
    correct.reset();
  }, [review.id]);

  function startEdit() {
    setDraftType(review.type);
    setDraftThemes(review.themes);
    setEditing(true);
  }

  function save() {
    correct.mutate(
      { id: review.id, type: draftType, themes: draftThemes },
      { onSuccess: () => setEditing(false) },
    );
  }

  const metaParts = [storeLabel(review.store)];
  if (review.app_version) metaParts.push(`v${review.app_version}`);
  if (review.country) metaParts.push(review.country);

  return (
    <div className={styles.wrap}>
      <div className={styles.head}>
        <Stars rating={review.rating} size={15} />
        <SentimentPill rating={review.rating} />
      </div>
      <div className={styles.title}>{review.title}</div>
      <div className={styles.meta}>{metaParts.join(' · ')}</div>
      <div className={styles.body}>{review.body}</div>

      <div className={styles.tagsSection}>
        <div className={styles.tagsHead}>
          <span className={styles.sectionLabel}>Tags</span>
          {!editing && (
            <button type="button" className={styles.correctBtn} onClick={startEdit}>
              Correct
            </button>
          )}
        </div>

        {!editing ? (
          <>
            <div className={styles.tagRow}>
              <TypeChip type={review.type} large />
              {review.themes.map((t) => (
                <ThemeChip key={t} label={themeLabel(t)} large />
              ))}
            </div>
            <div className={styles.provenance}>
              Tagged by {provenanceLabel(review.type_source)}
            </div>
          </>
        ) : (
          <div className={styles.editor}>
            <div className={styles.editorLabel}>Type (single-select)</div>
            <div className={styles.editorChips}>
              {(labels.data?.types ?? []).map((t) => (
                <Chip
                  key={t}
                  label={capitalize(t)}
                  active={draftType === t}
                  onClick={() => setDraftType(t)}
                />
              ))}
            </div>

            <div className={styles.editorLabel}>Themes (multi-select)</div>
            <div className={styles.editorChips}>
              {(labels.data?.themes ?? []).map((t) => (
                <Chip
                  key={t}
                  label={themeLabel(t)}
                  active={draftThemes.includes(t)}
                  onClick={() =>
                    setDraftThemes((current) =>
                      current.includes(t) ? current.filter((x) => x !== t) : [...current, t],
                    )
                  }
                />
              ))}
            </div>

            <div className={styles.editorActions}>
              {correct.isError && (
                <span className={styles.editError}>
                  {correct.error instanceof Error ? correct.error.message : 'Save failed'}
                </span>
              )}
              <button
                type="button"
                className={styles.cancelBtn}
                onClick={() => {
                  setEditing(false);
                  correct.reset();
                }}
              >
                Cancel
              </button>
              <button
                type="button"
                className={styles.saveBtn}
                disabled={correct.isPending || draftType === ''}
                onClick={save}
              >
                {correct.isPending ? 'Saving…' : 'Save correction'}
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
