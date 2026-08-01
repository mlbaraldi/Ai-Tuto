package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func Test_Load_defaults_when_no_file(t *testing.T) {
	// Given — isolated HOME so no real config leaks in
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("TUTO_API_KEY", "sk-defaults")
	t.Setenv("TUTO_MODEL", "")
	wd, _ := os.Getwd()
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	// When
	cfg, err := Load(Overrides{})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Model != DefaultModel {
		t.Errorf("Model = %q, want %q", cfg.Model, DefaultModel)
	}
	if cfg.Language != DefaultLanguage {
		t.Errorf("Language = %q, want %q", cfg.Language, DefaultLanguage)
	}
	if cfg.BaseURL != DefaultBaseURL {
		t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, DefaultBaseURL)
	}
	if cfg.PollInterval != 30*time.Second {
		t.Errorf("PollInterval = %v, want 30s", cfg.PollInterval)
	}
	if cfg.Debounce != 5*time.Second {
		t.Errorf("Debounce = %v, want 5s", cfg.Debounce)
	}
	if cfg.TutoFile != DefaultTutoFile {
		t.Errorf("TutoFile = %q, want %q", cfg.TutoFile, DefaultTutoFile)
	}
	if !cfg.Readme {
		t.Errorf("Readme = false, want true (default)")
	}
	if cfg.Repo != wd {
		t.Errorf("Repo = %q, want cwd %q", cfg.Repo, wd)
	}
	if len(cfg.TipTypes) != 5 {
		t.Errorf("len(TipTypes) = %d, want 5", len(cfg.TipTypes))
	}
}

func Test_Load_requires_api_key(t *testing.T) {
	// Given — no key anywhere
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("TUTO_API_KEY", "")

	// When
	_, err := Load(Overrides{})

	// Then
	if err == nil {
		t.Fatal("Load() error = nil, want ErrNoAPIKey")
	}
}

func Test_Load_env_api_key_wins(t *testing.T) {
	// Given
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("TUTO_API_KEY", "sk-env-key")

	// When
	cfg, err := Load(Overrides{})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.APIKey != "sk-env-key" {
		t.Errorf("APIKey = %q, want sk-env-key", cfg.APIKey)
	}
}

func Test_Load_file_overrides_defaults(t *testing.T) {
	// Given — config file with explicit values
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("TUTO_API_KEY", "sk-env")
	cfgDir := filepath.Join(dir, ".config", "tuto")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tomlContent := `
repo = "/tmp/meurepo"
model = "kimi-k2.7-code"
language = "en-US"
base_url = "https://exemplo.com/v1"
poll_interval = "10s"
debounce = "2s"
tip_types = ["seguranca", "bug"]
`
	if err := os.WriteFile(filepath.Join(cfgDir, "config.toml"), []byte(tomlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	cfg, err := Load(Overrides{})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Repo != "/tmp/meurepo" {
		t.Errorf("Repo = %q, want /tmp/meurepo", cfg.Repo)
	}
	if cfg.Model != "kimi-k2.7-code" {
		t.Errorf("Model = %q", cfg.Model)
	}
	if cfg.Language != "en-US" {
		t.Errorf("Language = %q, want en-US", cfg.Language)
	}
	if cfg.BaseURL != "https://exemplo.com/v1" {
		t.Errorf("BaseURL = %q", cfg.BaseURL)
	}
	if cfg.PollInterval != 10*time.Second {
		t.Errorf("PollInterval = %v, want 10s", cfg.PollInterval)
	}
	if len(cfg.TipTypes) != 2 {
		t.Errorf("len(TipTypes) = %d, want 2", len(cfg.TipTypes))
	}
}

func Test_Load_overrides_beat_file(t *testing.T) {
	// Given — file says model X, override says Y
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("TUTO_API_KEY", "sk-env")
	cfgDir := filepath.Join(dir, ".config", "tuto")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "config.toml"), []byte("model = \"glm-5.2\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	model := "grok-4.5"

	// When
	cfg, err := Load(Overrides{Model: &model})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Model != "grok-4.5" {
		t.Errorf("Model = %q, want grok-4.5 (override)", cfg.Model)
	}
}

func Test_Load_explicit_config_path(t *testing.T) {
	// Given — explicit --config path
	dir := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("TUTO_API_KEY", "sk-env")
	path := filepath.Join(dir, "custom.toml")
	if err := os.WriteFile(path, []byte("model = \"qwen3.7-max\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	cfg, err := Load(Overrides{ConfigFile: &path})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Model != "qwen3.7-max" {
		t.Errorf("Model = %q, want qwen3.7-max", cfg.Model)
	}
}

func Test_Load_tip_types_flag_replaces_all(t *testing.T) {
	// Given
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("TUTO_API_KEY", "sk-env")
	tipTypes := "performance"

	// When
	cfg, err := Load(Overrides{TipTypes: &tipTypes})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.TipTypes) != 1 || cfg.TipTypes[0] != "performance" {
		t.Errorf("TipTypes = %v, want [performance]", cfg.TipTypes)
	}
}

func Test_Load_tip_types_flag_empty_means_all(t *testing.T) {
	// Given
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("TUTO_API_KEY", "sk-env")
	empty := ""

	// When
	cfg, err := Load(Overrides{TipTypes: &empty})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg.TipTypes) != 5 {
		t.Errorf("len(TipTypes) = %d, want 5 (all)", len(cfg.TipTypes))
	}
}

func Test_Load_unknown_tip_type_returns_error(t *testing.T) {
	// Given
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("TUTO_API_KEY", "sk-env")
	bad := "misticismo"

	// When
	_, err := Load(Overrides{TipTypes: &bad})

	// Then
	if err == nil {
		t.Fatal("Load() error = nil, want ErrUnknownTipType")
	}
}

func Test_readOpencodeKey_from_auth_json(t *testing.T) {
	// Given
	dir := t.TempDir()
	path := filepath.Join(dir, "auth.json")
	content := `{"opencode-go":{"type":"api","key":"sk-do-teste"}}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	// When
	key, err := readOpencodeKey(path)
	// Then
	if err != nil {
		t.Fatalf("readOpencodeKey() error = %v", err)
	}
	if key != "sk-do-teste" {
		t.Errorf("key = %q, want sk-do-teste", key)
	}
}

func Test_Load_resolves_key_from_opencode_auth(t *testing.T) {
	// Given — opencode auth.json present with opencode-go key
	dataHome := t.TempDir()
	opencodeDir := filepath.Join(dataHome, "opencode")
	if err := os.MkdirAll(opencodeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	auth := `{"opencode-go":{"type":"api","key":"sk-do-auth-json"}}`
	if err := os.WriteFile(filepath.Join(opencodeDir, "auth.json"), []byte(auth), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", dataHome)
	t.Setenv("TUTO_API_KEY", "")

	// When
	cfg, err := Load(Overrides{})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.APIKey != "sk-do-auth-json" {
		t.Errorf("APIKey = %q, want sk-do-auth-json", cfg.APIKey)
	}
}

func Test_Load_tuto_file_and_readme_from_file(t *testing.T) {
	// Given — config file disables readme and renames tuto file
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("TUTO_API_KEY", "sk-env")
	cfgDir := filepath.Join(dir, ".config", "tuto")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	tomlContent := "tuto_file = \"docs/dicas.md\"\nreadme = false\n"
	if err := os.WriteFile(filepath.Join(cfgDir, "config.toml"), []byte(tomlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	// When
	cfg, err := Load(Overrides{})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.TutoFile != "docs/dicas.md" {
		t.Errorf("TutoFile = %q, want docs/dicas.md", cfg.TutoFile)
	}
	if cfg.Readme {
		t.Errorf("Readme = true, want false")
	}
}

func Test_Load_readme_override_beats_file(t *testing.T) {
	// Given — file disables readme, override re-enables it
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("TUTO_API_KEY", "sk-env")
	cfgDir := filepath.Join(dir, ".config", "tuto")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "config.toml"), []byte("readme = false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	readme := true

	// When
	cfg, err := Load(Overrides{Readme: &readme})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.Readme {
		t.Errorf("Readme = false, want true (override)")
	}
}

func Test_Load_tuto_file_env(t *testing.T) {
	// Given
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("TUTO_API_KEY", "sk-env")
	t.Setenv("TUTO_TUTO_FILE", "TUTO.md")

	// When
	cfg, err := Load(Overrides{})
	// Then
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.TutoFile != "TUTO.md" {
		t.Errorf("TutoFile = %q, want TUTO.md", cfg.TutoFile)
	}
}
