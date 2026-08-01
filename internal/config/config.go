// Package config resolves tuto's runtime configuration from defaults, a TOML
// file, environment variables and CLI overrides, in that order of precedence.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"tuto/internal/types"

	"github.com/BurntSushi/toml"
)

const (
	// DefaultBaseURL is the OpenAI-compatible endpoint of the opencode-go
	// provider, which is the only provider tuto ships with.
	DefaultBaseURL = "https://opencode.ai/zen/go/v1"
	// DefaultModel is the fast, economical lane used for tips.
	DefaultModel = "deepseek-v4-flash"
	// DefaultLanguage is the language Tuto writes tips in.
	DefaultLanguage = "pt-BR"
	// DefaultTutoFile is the tips file Tuto maintains at the repo root.
	DefaultTutoFile = "tuto.md"

	defaultPollInterval = 30 * time.Second
	defaultDebounce     = 5 * time.Second
)

// Config is the fully resolved, immutable runtime configuration.
type Config struct {
	Repo         string
	Model        string
	Language     string
	BaseURL      string
	APIKey       string
	PollInterval time.Duration
	Debounce     time.Duration
	TipTypes     []types.TipCategory
	// TutoFile is the tips file path relative to the repo root, or "" when
	// tuto.md maintenance is disabled.
	TutoFile string
	// Readme controls whether the project README is sent as context.
	Readme bool
}

// Overrides carries the CLI flag values that win over file and defaults.
// Zero values mean "not provided"; use the pointer fields for that decision.
type Overrides struct {
	Repo        *string
	ConfigFile  *string
	Model       *string
	Language    *string
	BaseURL     *string
	Poll        *time.Duration
	Debounce    *time.Duration
	TipTypes    *string // comma-separated, empty string means "all"
	TutoFile    *string // empty string disables tuto.md maintenance
	Readme      *bool
	ShowVersion bool
}

// fileConfig mirrors the TOML structure of the config file.
type fileConfig struct {
	Repo         string        `toml:"repo"`
	Model        string        `toml:"model"`
	Language     string        `toml:"language"`
	BaseURL      string        `toml:"base_url"`
	APIKey       string        `toml:"api_key"`
	PollInterval time.Duration `toml:"poll_interval"`
	Debounce     time.Duration `toml:"debounce"`
	TipTypes     []string      `toml:"tip_types"`
	TutoFile     string        `toml:"tuto_file"`
	Readme       *bool         `toml:"readme"`
}

// ErrUnknownTipType is returned when the config or flags name a tip category
// that does not exist.
type ErrUnknownTipType struct {
	Category string
}

func (e ErrUnknownTipType) Error() string {
	return fmt.Sprintf("config: unknown tip type %q", e.Category)
}

// allTipTypes lists every known category, in display order.
var allTipTypes = []types.TipCategory{
	types.CategoryBestPractices,
	types.CategorySecurity,
	types.CategoryPerformance,
	types.CategoryBug,
	types.CategoryArchitecture,
}

// Load resolves the configuration with the precedence
// defaults < config file < environment < CLI overrides.
func Load(ov Overrides) (Config, error) {
	cfg := Config{
		Model:        DefaultModel,
		Language:     DefaultLanguage,
		BaseURL:      DefaultBaseURL,
		PollInterval: defaultPollInterval,
		Debounce:     defaultDebounce,
		TipTypes:     append([]types.TipCategory(nil), allTipTypes...),
		TutoFile:     DefaultTutoFile,
		Readme:       true,
	}

	if path, err := configFilePath(ov); err != nil {
		return Config{}, err
	} else if path != "" {
		fc, err := parseFile(path)
		if err != nil {
			return Config{}, err
		}
		if err := cfg.applyFile(fc); err != nil {
			return Config{}, err
		}
	}

	if err := cfg.applyEnv(); err != nil {
		return Config{}, err
	}
	if err := cfg.applyOverrides(ov); err != nil {
		return Config{}, err
	}
	if err := cfg.resolveAPIKey(); err != nil {
		return Config{}, err
	}
	if cfg.Repo == "" {
		wd, err := os.Getwd()
		if err != nil {
			return Config{}, fmt.Errorf("config: get repo from cwd: %w", err)
		}
		cfg.Repo = wd
	}
	abs, err := filepath.Abs(cfg.Repo)
	if err != nil {
		return Config{}, fmt.Errorf("config: absolutize repo %q: %w", cfg.Repo, err)
	}
	cfg.Repo = abs
	return cfg, nil
}

// configFilePath returns the config file to read, or "" when none exists and
// none was explicitly requested.
func configFilePath(ov Overrides) (string, error) {
	if ov.ConfigFile != nil && *ov.ConfigFile != "" {
		if _, err := os.Stat(*ov.ConfigFile); err != nil {
			return "", fmt.Errorf("config: %w", err)
		}
		return *ov.ConfigFile, nil
	}
	for _, candidate := range []string{
		filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tuto", "config.toml"),
		filepath.Join(userHomeDir(), ".config", "tuto", "config.toml"),
	} {
		if candidate == "" {
			continue
		}
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", nil
}

func userHomeDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	h, _ := os.UserHomeDir()
	return h
}

func parseFile(path string) (fileConfig, error) {
	var fc fileConfig
	if _, err := toml.DecodeFile(path, &fc); err != nil {
		return fileConfig{}, fmt.Errorf("config: parse %s: %w", path, err)
	}
	return fc, nil
}
