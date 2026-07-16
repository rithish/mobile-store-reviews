package factory

import (
	"git.redbus.com/platforms/mobile-store-reviews/internal/config"
	"git.redbus.com/platforms/mobile-store-reviews/internal/notify"
	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

// NewServiceFromConfig builds a notify Service, or nil if alerts are disabled.
func NewServiceFromConfig(cfg *config.Config, st *store.Store) *notify.Service {
	nc := cfg.Notify
	if !nc.GoogleChatEnabled || nc.GoogleChatWebhook == "" {
		return notify.NewService(st, nil, notify.Config{Enabled: false})
	}
	sender := notify.NewGoogleChatSender(notify.GoogleChatConfig{
		WebhookURL:   nc.GoogleChatWebhook,
		DashboardURL: nc.DashboardURL,
	})
	return notify.NewService(st, sender, notify.Config{
		Enabled:      true,
		MinSeverity:  nc.MinSeverity,
		DashboardURL: nc.DashboardURL,
	})
}
