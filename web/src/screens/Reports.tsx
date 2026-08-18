import { useEffect, useMemo, useState } from 'react';
import { useReport, useReports } from '../api/hooks';
import { ErrorState, Skeleton } from '../components/StateViews';
import TopBar from '../components/TopBar';
import styles from './Reports.module.css';

function downloadCsv(filename: string, csv: string) {
  const blob = new Blob([csv], { type: 'text/csv' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

/**
 * html_body is a full standalone HTML document (with its own <style>) meant
 * for the standalone /api/reports/{id}?format=html endpoint and email
 * clients. Injecting it as-is via dangerouslySetInnerHTML still connects its
 * <style> element to our real document - there is no subtree scoping outside
 * Shadow DOM, so the server's bare `body`/`table`/`h1` selectors would
 * cascade onto the whole dashboard. Parse it, strip <style>/<script>, and
 * keep only the body's markup so our own .htmlBody rules apply instead.
 *
 * This is containment for a TRUSTED-ORIGIN document only: html_body is produced by our
 * own internal/report/render.go, which escapes every interpolated value with
 * html.EscapeString, so the only markup that ever reaches this function is our own
 * server template. It deliberately does NOT strip inline style= attributes, on*
 * handlers, or <iframe>/<object> tags, so this is NOT a general-purpose sanitizer —
 * do not reuse it against untrusted or user-supplied HTML.
 */
function sanitizeReportBody(html: string): string {
  const parsed = new DOMParser().parseFromString(html, 'text/html');
  parsed.querySelectorAll('style, script').forEach((el) => el.remove());
  return parsed.body.innerHTML;
}

export default function Reports() {
  const reports = useReports();
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const detail = useReport(selectedId);

  const rows = reports.data?.reports ?? [];

  useEffect(() => {
    if (selectedId === null && rows.length > 0) setSelectedId(rows[0].id);
  }, [rows, selectedId]);

  const htmlBody = detail.data?.html_body ?? '';
  const safeHtmlBody = useMemo(
    () => (htmlBody ? sanitizeReportBody(htmlBody) : ''),
    [htmlBody],
  );

  return (
    <>
      <TopBar title="Reports" subtitle="Digest history" />

      {reports.isPending ? (
        <div style={{ padding: 28 }}>
          <Skeleton height={120} radius={12} />
        </div>
      ) : reports.isError ? (
        <ErrorState
          title="Couldn't load reports"
          onRetry={() => {
            void reports.refetch();
          }}
        />
      ) : rows.length === 0 ? (
        <div style={{ padding: 40, textAlign: 'center', color: 'var(--text-faint)', fontSize: 13 }}>
          No reports yet. Generate one with <code>--report</code>.
        </div>
      ) : (
        <div className={styles.panes}>
          <div className={styles.historyPane}>
            {rows.map((r) => (
              <button
                key={r.id}
                type="button"
                onClick={() => setSelectedId(r.id)}
                className={
                  r.id === selectedId
                    ? `${styles.historyRow} ${styles.historyRowSelected}`
                    : styles.historyRow
                }
              >
                <div className={styles.historyTitle}>{r.title}</div>
                <div className={styles.historyPeriod}>
                  {r.period_start} – {r.period_end}
                </div>
                <div className={styles.historyGenerated}>Generated {r.created_at.slice(0, 10)}</div>
              </button>
            ))}
          </div>

          <div className={styles.detailPane}>
            {detail.isPending ? (
              <Skeleton height={240} radius={12} />
            ) : detail.isError ? (
              <ErrorState
                title="Couldn't load this report"
                onRetry={() => {
                  void detail.refetch();
                }}
              />
            ) : detail.data ? (
              <>
                <div className={styles.detailHead}>
                  <div>
                    <div className={styles.detailTitle}>{detail.data.title}</div>
                    <div className={styles.detailPeriod}>
                      {detail.data.period_start} – {detail.data.period_end}
                    </div>
                  </div>
                  <button
                    type="button"
                    className={styles.csvBtn}
                    disabled={!detail.data.csv_body}
                    onClick={() =>
                      downloadCsv(`pulse-report-${detail.data!.id}.csv`, detail.data!.csv_body)
                    }
                  >
                    Download CSV
                  </button>
                </div>
                {/* Server-rendered digest from our own backend. html_body is a
                    standalone document with its own <style>; safeHtmlBody strips
                    that (and any <script>) so only the body markup is injected,
                    letting .htmlBody's own rules style it instead of the
                    server's bare, unscoped selectors leaking onto the whole app. */}
                <div className={styles.htmlBody} dangerouslySetInnerHTML={{ __html: safeHtmlBody }} />
              </>
            ) : null}
          </div>
        </div>
      )}
    </>
  );
}
