package report

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
)

// Mailer sends a report email.
type Mailer interface {
	Send(ctx context.Context, subject, htmlBody, csvBody string, recipients []string) error
}

// SMTPConfig configures the report mailer.
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

type smtpMailer struct {
	cfg SMTPConfig
}

func NewSMTPMailer(cfg SMTPConfig) Mailer {
	return &smtpMailer{cfg: cfg}
}

func (m *smtpMailer) Send(ctx context.Context, subject, htmlBody, csvBody string, recipients []string) error {
	if m.cfg.Host == "" || len(recipients) == 0 {
		return nil
	}
	port := m.cfg.Port
	if port == 0 {
		port = 587
	}
	from := m.cfg.From
	if from == "" {
		from = m.cfg.Username
	}

	var msg strings.Builder
	msg.WriteString("From: " + from + "\r\n")
	msg.WriteString("To: " + strings.Join(recipients, ", ") + "\r\n")
	msg.WriteString("Subject: " + subject + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\n")

	if csvBody != "" {
		boundary := "report-boundary-redbus"
		msg.WriteString("Content-Type: multipart/mixed; boundary=" + boundary + "\r\n\r\n")
		msg.WriteString("--" + boundary + "\r\n")
		msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n\r\n")
		msg.WriteString(htmlBody + "\r\n")
		msg.WriteString("--" + boundary + "\r\n")
		msg.WriteString("Content-Type: text/csv; charset=UTF-8\r\n")
		msg.WriteString("Content-Disposition: attachment; filename=\"report.csv\"\r\n\r\n")
		msg.WriteString(csvBody + "\r\n")
		msg.WriteString("--" + boundary + "--\r\n")
	} else {
		msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n\r\n")
		msg.WriteString(htmlBody)
	}

	addr := fmt.Sprintf("%s:%d", m.cfg.Host, port)
	auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	return smtp.SendMail(addr, auth, from, recipients, []byte(msg.String()))
}
