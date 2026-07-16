package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAppliesDefaultsWhenFileMissing(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "does-not-exist.toml"))
	if err != nil {
		t.Fatalf("Load returned error for missing file: %v", err)
	}
	if cfg.Server.Address != "127.0.0.1:9000" {
		t.Errorf("default address = %q, want 127.0.0.1:9000", cfg.Server.Address)
	}
	if cfg.Database.Path != "reviews.db" {
		t.Errorf("default db path = %q, want reviews.db", cfg.Database.Path)
	}
}

func TestLoadReadsValuesAndKeepsDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	contents := `
[server]
address = "127.0.0.1:8080"
`
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Address != "127.0.0.1:8080" {
		t.Errorf("address = %q, want 127.0.0.1:8080", cfg.Server.Address)
	}
	if cfg.Database.Path != "reviews.db" {
		t.Errorf("db path = %q, want default reviews.db", cfg.Database.Path)
	}
}

func TestLoadTaggingDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Tagging.RulesPath != "rules.toml" {
		t.Errorf("RulesPath = %q, want rules.toml", cfg.Tagging.RulesPath)
	}
	if cfg.Tagging.BatchSize != 100 {
		t.Errorf("BatchSize = %d, want 100", cfg.Tagging.BatchSize)
	}
	if cfg.LLM.Model != "gemini-2.0-flash" {
		t.Errorf("Model = %q, want gemini-2.0-flash", cfg.LLM.Model)
	}
}

func TestLoadAnalyticsDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Analytics.RecentDays != 7 {
		t.Errorf("RecentDays = %d, want 7", cfg.Analytics.RecentDays)
	}
	if cfg.Analytics.BaselineDays != 28 {
		t.Errorf("BaselineDays = %d, want 28", cfg.Analytics.BaselineDays)
	}
	if cfg.Analytics.RelativeThresholdPct != 50 {
		t.Errorf("RelativeThresholdPct = %v, want 50", cfg.Analytics.RelativeThresholdPct)
	}
	if cfg.Analytics.ZThreshold != 2 {
		t.Errorf("ZThreshold = %v, want 2", cfg.Analytics.ZThreshold)
	}
	if cfg.Analytics.VolumeFloor != 5 {
		t.Errorf("VolumeFloor = %d, want 5", cfg.Analytics.VolumeFloor)
	}
}

func TestLoadNotifyDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Notify.MinSeverity != "medium" {
		t.Errorf("MinSeverity = %q, want medium", cfg.Notify.MinSeverity)
	}
	if cfg.Notify.DashboardURL != "http://127.0.0.1:9000" {
		t.Errorf("DashboardURL = %q", cfg.Notify.DashboardURL)
	}
	if cfg.Notify.GoogleChatEnabled {
		t.Error("GoogleChatEnabled should default false")
	}
}

func TestLoadRejectsNonLoopbackAddress(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(`
[server]
address = "0.0.0.0:9000"
`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("Load should reject non-loopback server.address")
	}
}

func TestLoadAcceptsLocalhostAddress(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(`
[server]
address = "localhost:9000"
`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Address != "localhost:9000" {
		t.Errorf("address = %q, want localhost:9000", cfg.Server.Address)
	}
}

func TestLoadIngestDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.GooglePlayPackage == "" {
		t.Error("expected default google play package")
	}
	if cfg.Ingest.BackfillMonths != 12 {
		t.Errorf("BackfillMonths = %d, want 12", cfg.Ingest.BackfillMonths)
	}
	if cfg.Ingest.RequestDelay != "500ms" {
		t.Errorf("RequestDelay = %q, want 500ms", cfg.Ingest.RequestDelay)
	}
}
