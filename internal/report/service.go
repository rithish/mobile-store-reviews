package report

import (
	"context"
	"fmt"
)

// ReportStore builds and persists digests.
type ReportStore interface {
	BuildDigest(ctx context.Context, periodDays int) (Digest, error)
	InsertReport(ctx context.Context, r Report) (int64, error)
}

// Service generates and optionally emails periodic reports.
type Service struct {
	store      ReportStore
	mailer     Mailer
	periodDays int
	recipients []string
	attachCSV  bool
}

type Config struct {
	PeriodDays int
	Recipients []string
	AttachCSV  bool
}

func NewService(st ReportStore, mailer Mailer, cfg Config) *Service {
	if cfg.PeriodDays <= 0 {
		cfg.PeriodDays = 7
	}
	return &Service{
		store: st, mailer: mailer,
		periodDays: cfg.PeriodDays, recipients: cfg.Recipients,
		attachCSV: cfg.AttachCSV,
	}
}

// Generate builds, stores, and optionally emails a report. Returns the new report id.
func (s *Service) Generate(ctx context.Context) (int64, error) {
	d, err := s.store.BuildDigest(ctx, s.periodDays)
	if err != nil {
		return 0, fmt.Errorf("report: build digest: %w", err)
	}
	html := renderHTML(d)
	csv := ""
	if s.attachCSV {
		csv = renderCSV(d)
	}
	id, err := s.store.InsertReport(ctx, Report{
		PeriodStart: d.PeriodStart,
		PeriodEnd:   d.PeriodEnd,
		Title:       d.Title,
		HTMLBody:    html,
		CSVBody:     csv,
	})
	if err != nil {
		return 0, err
	}
	if s.mailer != nil && len(s.recipients) > 0 {
		if err := s.mailer.Send(ctx, d.Title, html, csv, s.recipients); err != nil {
			return id, fmt.Errorf("report: send email: %w", err)
		}
	}
	return id, nil
}
