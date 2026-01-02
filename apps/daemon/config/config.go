package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config holds all application configuration.
type Config struct {
	Database    DatabaseConfig    `toml:"database"`
	Attachments AttachmentsConfig `toml:"attachments"`
	Server      ServerConfig      `toml:"server"`
	Inngest     InngestConfig     `toml:"inngest"`
	Sync        SyncConfig        `toml:"sync"`
	Write       WriteConfig       `toml:"write"`
	Log         LogConfig         `toml:"log"`
}

// DatabaseConfig holds database settings.
type DatabaseConfig struct {
	Path string `toml:"path"`
}

// AttachmentsConfig holds attachment storage settings.
type AttachmentsConfig struct {
	Directory string `toml:"directory"`
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Address string `toml:"address"`
}

// InngestConfig holds Inngest-specific settings.
// Note: INNGEST_EVENT_KEY and INNGEST_SIGNING_KEY are read by the SDK directly.
type InngestConfig struct {
	AppID string `toml:"app_id"`
	Dev   *bool  `toml:"dev"` // pointer to distinguish unset from false
}

// SyncConfig holds sync settings.
type SyncConfig struct {
	Cron string `toml:"cron"`
}

// WriteConfig holds write operation settings.
type WriteConfig struct {
	MaxAppendBytes  int    `toml:"max_append_bytes"`
	AppendSeparator string `toml:"append_separator"`
	DefaultAccount  string `toml:"default_account"`
	DefaultFolder   string `toml:"default_folder"`
}

// LogConfig holds logging settings.
type LogConfig struct {
	Level string `toml:"level"`
}

// Load reads configuration from the specified path.
// If path is empty, it uses the default config path (file may not exist).
// If path is explicitly provided and doesn't exist, an error is returned.
func Load(path string) (*Config, error) {
	cfg := defaults()

	explicitPath := path != ""
	if !explicitPath {
		path = defaultConfigPath()
	}
	path = expandPath(path)

	// Check if config file exists
	if _, err := os.Stat(path); err == nil {
		if _, err := toml.DecodeFile(path, cfg); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
	} else if os.IsNotExist(err) {
		// If user explicitly specified a path, it must exist
		if explicitPath {
			return nil, fmt.Errorf("config file not found: %s", path)
		}
		// Default path not existing is fine - use defaults
	} else {
		return nil, fmt.Errorf("stat config %s: %w", path, err)
	}

	// Expand paths after loading
	cfg.Database.Path = expandPath(cfg.Database.Path)
	cfg.Attachments.Directory = expandPath(cfg.Attachments.Directory)

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

// defaults returns a Config with sensible default values.
func defaults() *Config {
	devMode := true
	return &Config{
		Database: DatabaseConfig{
			Path: "~/.desert-pickle/notes.db",
		},
		Attachments: AttachmentsConfig{
			Directory: "~/.desert-pickle/attachments",
		},
		Server: ServerConfig{
			Address: "127.0.0.1:8690",
		},
		Inngest: InngestConfig{
			AppID: "desert-pickle-daemon",
			Dev:   &devMode,
		},
		Sync: SyncConfig{
			Cron: "*/5 * * * *",
		},
		Write: WriteConfig{
			MaxAppendBytes:  0, // unlimited
			AppendSeparator: "",
			DefaultAccount:  "iCloud",
			DefaultFolder:   "Notes",
		},
		Log: LogConfig{
			Level: "info",
		},
	}
}

// defaultConfigPath returns the default configuration file path.
func defaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".desert-pickle", "config.toml")
}

// expandPath expands ~ to the user's home directory.
func expandPath(path string) string {
	if path == "" {
		return path
	}
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}
	return path
}

// validate checks that the configuration is valid.
func (c *Config) validate() error {
	if c.Database.Path == "" {
		return fmt.Errorf("database.path is required")
	}
	if c.Attachments.Directory == "" {
		return fmt.Errorf("attachments.directory is required")
	}
	if c.Server.Address == "" {
		return fmt.Errorf("server.address is required")
	}
	if c.Inngest.AppID == "" {
		return fmt.Errorf("inngest.app_id is required")
	}
	if c.Sync.Cron == "" {
		return fmt.Errorf("sync.cron is required")
	}
	if c.Write.DefaultAccount == "" {
		return fmt.Errorf("write.default_account is required")
	}
	if c.Write.DefaultFolder == "" {
		return fmt.Errorf("write.default_folder is required")
	}
	return nil
}

// DevMode returns whether Inngest dev mode is enabled.
// Defaults to true if not explicitly set.
func (c *Config) DevMode() bool {
	if c.Inngest.Dev == nil {
		return true
	}
	return *c.Inngest.Dev
}

// LogLevel returns the parsed log level.
// Returns "info" if the level is not recognized.
func (c *Config) LogLevel() string {
	switch strings.ToLower(c.Log.Level) {
	case "debug", "info", "warn", "error":
		return strings.ToLower(c.Log.Level)
	default:
		return "info"
	}
}
