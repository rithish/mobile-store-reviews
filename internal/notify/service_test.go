package notify

import (
	"context"
	"testing"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
)

type fakeAlertStore struct {
	trends   []analytics.Trend
	marked   []int64
	examples []ReviewSnippet
}

func (f *fakeAlertStore) ListTrendsPendingAlert(ctx context.Context) ([]analytics.Trend, error) {
	return f.trends, nil
}

func (f *fakeAlertStore) MarkTrendAlerted(ctx context.Context, trendID int64, at string) error {
	f.marked = append(f.marked, trendID)
	return nil
}

func (f *fakeAlertStore) ExampleReviewsForTrend(ctx context.Context, trend analytics.Trend, limit int) ([]ReviewSnippet, error) {
	return f.examples, nil
}

type fakeSender struct {
	sent int
}

func (f *fakeSender) Send(ctx context.Context, trend analytics.Trend, examples []ReviewSnippet) error {
	f.sent++
	return nil
}

func TestSendPendingSkipsWhenDisabled(t *testing.T) {
	st := &fakeAlertStore{trends: []analytics.Trend{{ID: 1, Severity: analytics.SeverityHigh}}}
	svc := NewService(st, &fakeSender{}, Config{Enabled: false})
	n, err := svc.SendPending(context.Background())
	if err != nil || n != 0 {
		t.Fatalf("SendPending disabled = %d, %v", n, err)
	}
}

func TestSendPendingFiltersBySeverity(t *testing.T) {
	st := &fakeAlertStore{trends: []analytics.Trend{
		{ID: 1, Severity: analytics.SeverityLow, LastSeenAt: "t"},
		{ID: 2, Severity: analytics.SeverityHigh, LastSeenAt: "t"},
	}}
	snd := &fakeSender{}
	svc := NewService(st, snd, Config{Enabled: true, MinSeverity: analytics.SeverityMedium})
	n, err := svc.SendPending(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 || snd.sent != 1 {
		t.Fatalf("sent = %d sender=%d, want 1", n, snd.sent)
	}
	if len(st.marked) != 1 || st.marked[0] != 2 {
		t.Fatalf("marked = %v, want [2]", st.marked)
	}
}

func TestSendPendingMarksAfterSend(t *testing.T) {
	st := &fakeAlertStore{trends: []analytics.Trend{
		{ID: 9, Severity: analytics.SeverityMedium, LastSeenAt: "2026-06-01T00:00:00Z"},
	}}
	snd := &fakeSender{}
	svc := NewService(st, snd, Config{Enabled: true, MinSeverity: analytics.SeverityLow})
	n, err := svc.SendPending(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("SendPending = %d, %v", n, err)
	}
	if st.marked[0] != 9 {
		t.Errorf("marked id = %d, want 9", st.marked[0])
	}
}
