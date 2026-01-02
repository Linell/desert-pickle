package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("failed to get home dir: %v", err)
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty", "", ""},
		{"absolute", "/foo/bar", "/foo/bar"},
		{"relative", "foo/bar", "foo/bar"},
		{"tilde prefix", "~/foo/bar", filepath.Join(home, "foo/bar")},
		{"tilde only", "~", "~"}, // only ~/ is expanded
		{"tilde in middle", "/foo/~/bar", "/foo/~/bar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expandPath(tt.input)
			if got != tt.expected {
				t.Errorf("expandPath(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestDefaults(t *testing.T) {
	cfg := defaults()

	if cfg.Database.Path == "" {
		t.Error("expected non-empty database path")
	}
	if cfg.Attachments.Directory == "" {
		t.Error("expected non-empty attachments directory")
	}
	if cfg.Server.Address == "" {
		t.Error("expected non-empty server address")
	}
	if cfg.Inngest.AppID == "" {
		t.Error("expected non-empty app ID")
	}
	if cfg.Inngest.Dev == nil || !*cfg.Inngest.Dev {
		t.Error("expected dev mode to default to true")
	}
	if cfg.Sync.Cron == "" {
		t.Error("expected non-empty cron")
	}
	if cfg.Write.DefaultAccount == "" {
		t.Error("expected non-empty default account")
	}
	if cfg.Write.DefaultFolder == "" {
		t.Error("expected non-empty default folder")
	}
}

func TestConfigValidate(t *testing.T) {
	// Valid config
	cfg := defaults()
	cfg.Database.Path = "/tmp/test.db"
	cfg.Attachments.Directory = "/tmp/attachments"
	if err := cfg.validate(); err != nil {
		t.Errorf("valid config failed validation: %v", err)
	}

	// Test each required field
	tests := []struct {
		name   string
		modify func(*Config)
	}{
		{"missing database path", func(c *Config) { c.Database.Path = "" }},
		{"missing attachments dir", func(c *Config) { c.Attachments.Directory = "" }},
		{"missing server address", func(c *Config) { c.Server.Address = "" }},
		{"missing app id", func(c *Config) { c.Inngest.AppID = "" }},
		{"missing cron", func(c *Config) { c.Sync.Cron = "" }},
		{"missing default account", func(c *Config) { c.Write.DefaultAccount = "" }},
		{"missing default folder", func(c *Config) { c.Write.DefaultFolder = "" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := defaults()
			cfg.Database.Path = "/tmp/test.db"
			cfg.Attachments.Directory = "/tmp/attachments"
			tt.modify(cfg)
			if err := cfg.validate(); err == nil {
				t.Error("expected validation error, got nil")
			}
		})
	}
}

func TestDevMode(t *testing.T) {
	cfg := &Config{}

	// nil defaults to true
	cfg.Inngest.Dev = nil
	if !cfg.DevMode() {
		t.Error("expected DevMode() to return true when Dev is nil")
	}

	// explicit true
	b := true
	cfg.Inngest.Dev = &b
	if !cfg.DevMode() {
		t.Error("expected DevMode() to return true when Dev is true")
	}

	// explicit false
	b = false
	cfg.Inngest.Dev = &b
	if cfg.DevMode() {
		t.Error("expected DevMode() to return false when Dev is false")
	}
}

func TestLogLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"debug", "debug"},
		{"DEBUG", "debug"},
		{"info", "info"},
		{"INFO", "info"},
		{"warn", "warn"},
		{"WARN", "warn"},
		{"error", "error"},
		{"ERROR", "error"},
		{"invalid", "info"},
		{"", "info"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			cfg := &Config{Log: LogConfig{Level: tt.input}}
			if got := cfg.LogLevel(); got != tt.expected {
				t.Errorf("LogLevel() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestLoadWithDefaults(t *testing.T) {
	// Load with no config file should use defaults
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Inngest.AppID != "desert-pickle-daemon" {
		t.Errorf("expected default app ID, got %q", cfg.Inngest.AppID)
	}
}

func TestLoadExplicitPathNotFound(t *testing.T) {
	_, err := Load("/nonexistent/path/config.toml")
	if err == nil {
		t.Error("expected error for non-existent explicit path")
	}
}

func TestLoadFromFile(t *testing.T) {
	// Create a temp config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `
[database]
path = "/custom/db.sqlite"

[inngest]
app_id = "custom-app"
dev = false

[sync]
cron = "0 * * * *"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Database.Path != "/custom/db.sqlite" {
		t.Errorf("Database.Path = %q, want %q", cfg.Database.Path, "/custom/db.sqlite")
	}
	if cfg.Inngest.AppID != "custom-app" {
		t.Errorf("Inngest.AppID = %q, want %q", cfg.Inngest.AppID, "custom-app")
	}
	if cfg.DevMode() {
		t.Error("expected DevMode() to be false")
	}
	if cfg.Sync.Cron != "0 * * * *" {
		t.Errorf("Sync.Cron = %q, want %q", cfg.Sync.Cron, "0 * * * *")
	}

	// Should still have defaults for unspecified values
	if cfg.Server.Address != "127.0.0.1:8690" {
		t.Errorf("Server.Address = %q, want default", cfg.Server.Address)
	}
}

func TestLoadPartialConfig(t *testing.T) {
	// Partial config should merge with defaults
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `
[database]
path = "/custom/path.db"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Custom value
	if cfg.Database.Path != "/custom/path.db" {
		t.Errorf("Database.Path = %q, want custom path", cfg.Database.Path)
	}

	// Defaults preserved
	if cfg.Inngest.AppID != "desert-pickle-daemon" {
		t.Errorf("Inngest.AppID = %q, want default", cfg.Inngest.AppID)
	}
	if !cfg.DevMode() {
		t.Error("expected DevMode() to be true (default)")
	}
}

func TestLoadExpandsTildePaths(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("failed to get home dir: %v", err)
	}

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `
[database]
path = "~/mydb.sqlite"

[attachments]
directory = "~/myattachments"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	expectedDB := filepath.Join(home, "mydb.sqlite")
	if cfg.Database.Path != expectedDB {
		t.Errorf("Database.Path = %q, want %q", cfg.Database.Path, expectedDB)
	}

	expectedAttach := filepath.Join(home, "myattachments")
	if cfg.Attachments.Directory != expectedAttach {
		t.Errorf("Attachments.Directory = %q, want %q", cfg.Attachments.Directory, expectedAttach)
	}
}
