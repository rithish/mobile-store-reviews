package notify

import (
	"context"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
)

// ReviewSnippet is a short example review for alert context.
type ReviewSnippet struct {
	Rating int
	Title  string
	Body   string
}

// AlertStore loads trends and example reviews for notifications.
type AlertStore interface {
	ListTrendsPendingAlert(ctx context.Context) ([]analytics.Trend, error)
	MarkTrendAlerted(ctx context.Context, trendID int64, at string) error
	ExampleReviewsForTrend(ctx context.Context, trend analytics.Trend, limit int) ([]ReviewSnippet, error)
}

// Sender delivers one alert payload.
type Sender interface {
	Send(ctx context.Context, trend analytics.Trend, examples []ReviewSnippet) error
}

// Config controls alert delivery.
type Config struct {
	Enabled      bool
	MinSeverity  string
	DashboardURL string
}

// Service sends alerts for trends that have not been notified yet.
type Service struct {
	store   AlertStore
	sender  Sender
	cfg     Config
}

func NewService(st AlertStore, sender Sender, cfg Config) *Service {
	return &Service{store: st, cfg: cfg, sender: sender}
}

// SendPending alerts on all active trends with NULL alerted_at that meet severity.
// Returns the number of alerts sent.
func (s *Service) SendPending(ctx context.Context) (int, error) {
	if s.sender == nil || !s.cfg.Enabled {
		return 0, nil
	}
	minRank := severityRank(s.cfg.MinSeverity)
	if minRank == 0 {
		minRank = severityRank(analytics.SeverityMedium)
	}

	trends, err := s.store.ListTrendsPendingAlert(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, t := range trends {
		if severityRank(t.Severity) < minRank {
			continue
		}
		examples, err := s.store.ExampleReviewsForTrend(ctx, t, 3)
		if err != nil {
			return sent, err
		}
		if err := s.sender.Send(ctx, t, examples); err != nil {
			return sent, err
		}
		if err := s.store.MarkTrendAlerted(ctx, t.ID, t.LastSeenAt); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}

func severityRank(s string) int {
	switch s {
	case analytics.SeverityLow:
		return 1
	case analytics.SeverityMedium:
		return 2
	case analytics.SeverityHigh:
		return 3
	default:
		return 0
	}
}
