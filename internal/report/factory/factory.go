package factory

import (
	"strings"

	"git.redbus.com/platforms/mobile-store-reviews/internal/config"
	"git.redbus.com/platforms/mobile-store-reviews/internal/report"
	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

// NewServiceFromConfig builds a report Service.
func NewServiceFromConfig(cfg *config.Config, st *store.Store) *report.Service {
	var mailer report.Mailer
	if cfg.SMTP.Host != "" {
		mailer = report.NewSMTPMailer(report.SMTPConfig{
			Host: cfg.SMTP.Host, Port: cfg.SMTP.Port,
			Username: cfg.SMTP.Username, Password: cfg.SMTP.Password,
			From: cfg.SMTP.From,
		})
	}
	recipients := parseRecipients(cfg.Reports.Recipients)
	return report.NewService(st, mailer, report.Config{
		PeriodDays: cfg.Reports.PeriodDays,
		Recipients: recipients,
		AttachCSV:  cfg.Reports.AttachCSV,
	})
}

func parseRecipients(raw string) []string {
	if raw == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
