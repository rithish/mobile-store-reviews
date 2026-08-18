package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is the top-level application configuration.
type Config struct {
	Server     ServerConfig     `toml:"server"`
	Database   DatabaseConfig   `toml:"database"`
	App        AppConfig        `toml:"app"`
	Ingest     IngestConfig     `toml:"ingest"`
	GooglePlay GooglePlayConfig `toml:"google_play"`
	AppStore   AppStoreConfig   `toml:"app_store"`
	Tagging    TaggingConfig    `toml:"tagging"`
	Analytics  AnalyticsConfig  `toml:"analytics"`
	Notify     NotifyConfig     `toml:"notify"`
	Reports    ReportsConfig    `toml:"reports"`
	SMTP       SMTPConfig       `toml:"smtp"`
	LLM        LLMConfig        `toml:"llm"`
}

type ServerConfig struct {
	Address string `toml:"address"`
}

type DatabaseConfig struct {
	Path string `toml:"path"`
}

type AppConfig struct {
	Name              string `toml:"name"` // optional display name; see ResolveAppName
	GooglePlayPackage string `toml:"google_play_package"`
	AppStoreID        string `toml:"app_store_id"`   // numeric Apple app ID
	AppStoreSlug      string `toml:"app_store_slug"` // URL slug from apps.apple.com (required for web fetch)
	AppStoreCountry   string `toml:"app_store_country"`
}

// ResolveAppName picks the dashboard's display name, first non-empty wins:
// the explicit name, then the App Store slug de-hyphenated and title-cased,
// then the Google Play package verbatim.
//
// Deriving from the package's last dotted segment is deliberately avoided:
// "in.redbus.android" would yield "android".
func ResolveAppName(cfg AppConfig) string {
	if cfg.Name != "" {
		return cfg.Name
	}
	if cfg.AppStoreSlug != "" {
		words := strings.Split(cfg.AppStoreSlug, "-")
		for i, w := range words {
			if w == "" {
				continue
			}
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
		return strings.Join(words, " ")
	}
	return cfg.GooglePlayPackage
}

type IngestConfig struct {
	BackfillMonths int    `toml:"backfill_months"`
	RequestDelay   string `toml:"request_delay"`
}

type GooglePlayConfig struct {
	ServiceAccountJSON string `toml:"service_account_json"`
}

type AppStoreConfig struct {
	IssuerID       string `toml:"issuer_id"`
	KeyID          string `toml:"key_id"`
	PrivateKeyPath string `toml:"private_key_path"`
}

type TaggingConfig struct {
	RulesPath string `toml:"rules_path"`
	BatchSize int    `toml:"batch_size"`
}

type AnalyticsConfig struct {
	RecentDays           int     `toml:"recent_days"`
	BaselineDays         int     `toml:"baseline_days"`
	RelativeThresholdPct float64 `toml:"relative_threshold_pct"`
	ZThreshold           float64 `toml:"z_threshold"`
	VolumeFloor          int     `toml:"volume_floor"`
}

type NotifyConfig struct {
	GoogleChatEnabled bool   `toml:"google_chat_enabled"`
	GoogleChatWebhook string `toml:"google_chat_webhook"`
	MinSeverity       string `toml:"min_severity"`
	DashboardURL      string `toml:"dashboard_url"`
}

type ReportsConfig struct {
	PeriodDays int    `toml:"period_days"`
	Recipients string `toml:"recipients"` // comma-separated emails
	AttachCSV  bool   `toml:"attach_csv"`
}

type SMTPConfig struct {
	Host     string `toml:"host"`
	Port     int    `toml:"port"`
	Username string `toml:"username"`
	Password string `toml:"password"`
	From     string `toml:"from"`
}

type LLMConfig struct {
	APIKey  string `toml:"api_key"`
	Model   string `toml:"model"`
	BaseURL string `toml:"base_url"`
}

func defaults() *Config {
	return &Config{
		Server:   ServerConfig{Address: "127.0.0.1:9000"},
		Database: DatabaseConfig{Path: "reviews.db"},
		App: AppConfig{
			GooglePlayPackage: "in.redbus.android",
			AppStoreID:        "",
			AppStoreSlug:      "redbus-bus-train-booking-app",
			AppStoreCountry:   "in",
		},
		Ingest: IngestConfig{
			BackfillMonths: 12,
			RequestDelay:   "500ms",
		},
		Tagging: TaggingConfig{RulesPath: "rules.toml", BatchSize: 100},
		Analytics: AnalyticsConfig{
			RecentDays: 7, BaselineDays: 28,
			RelativeThresholdPct: 50, ZThreshold: 2, VolumeFloor: 5,
		},
		Notify: NotifyConfig{
			MinSeverity:  "medium",
			DashboardURL: "http://127.0.0.1:9000",
		},
		Reports: ReportsConfig{PeriodDays: 7},
		LLM:     LLMConfig{Model: "gemini-2.0-flash"},
	}
}

// Load reads configuration from path, layering file values over defaults.
// A missing file is not an error: defaults are returned.
func Load(path string) (*Config, error) {
	cfg := defaults()
	_, err := toml.DecodeFile(path, cfg)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, validate(cfg)
		}
		return nil, fmt.Errorf("config: decode %s: %w", path, err)
	}
	return cfg, validate(cfg)
}

func validate(cfg *Config) error {
	if err := validateLoopbackAddress(cfg.Server.Address); err != nil {
		return err
	}
	return nil
}

// validateLoopbackAddress ensures the HTTP server cannot bind to a non-loopback
// interface. Only 127.0.0.1 and localhost are allowed until authentication exists.
func validateLoopbackAddress(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("config: server.address %q: %w", addr, err)
	}
	host = strings.Trim(strings.ToLower(host), "[]")
	switch host {
	case "127.0.0.1", "localhost":
		return nil
	default:
		return fmt.Errorf("config: server.address must bind to 127.0.0.1 or localhost (got %q)", host)
	}
}
