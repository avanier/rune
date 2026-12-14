package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func TestLoadJSONFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	content := `{
  "target": {
    "url": "https://from-file.example",
    "username": "fileuser",
    "password": "filepass"
  },
  "collectors": ["system", "ap"],
  "scrape_interval": "15s",
  "log_level": "debug"
}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("RUNE_CONFIG", path)
	unsetRuneEnv(t, "RUNE_TARGET_URL", "RUNE_TARGET_USERNAME", "RUNE_TARGET_PASSWORD", "RUNE_COLLECTORS", "RUNE_SCRAPE_INTERVAL", "RUNE_LOG_LEVEL")

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	BindFlags(fs)
	cfg, err := Load(fs)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Target.URL != "https://from-file.example" {
		t.Fatalf("target.url=%q", cfg.Target.URL)
	}
	if cfg.Target.Username != "fileuser" || cfg.Target.Password != "filepass" {
		t.Fatalf("creds=%q/%q", cfg.Target.Username, cfg.Target.Password)
	}
	if len(cfg.Collectors) != 2 || cfg.Collectors[0] != "system" || cfg.Collectors[1] != "ap" {
		t.Fatalf("collectors=%v", cfg.Collectors)
	}
	if cfg.ScrapeInterval.Seconds() != 15 {
		t.Fatalf("interval=%v", cfg.ScrapeInterval)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("log_level=%q", cfg.LogLevel)
	}
}

func TestEnvOverridesJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	content := `{
  "target": {
    "url": "https://from-file.example",
    "username": "fileuser",
    "password": "filepass"
  },
  "log_level": "debug"
}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("RUNE_CONFIG", path)
	t.Setenv("RUNE_LOG_LEVEL", "warn")
	t.Setenv("RUNE_TARGET_PASSWORD", "envpass")

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	BindFlags(fs)
	cfg, err := Load(fs)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "warn" {
		t.Fatalf("log_level=%q want warn", cfg.LogLevel)
	}
	if cfg.Target.Password != "envpass" {
		t.Fatalf("target.password=%q want envpass", cfg.Target.Password)
	}
	if cfg.Target.URL != "https://from-file.example" {
		t.Fatalf("target.url=%q", cfg.Target.URL)
	}
}

func TestChangedFlagOverridesEnv(t *testing.T) {
	unsetRuneEnv(t, "RUNE_CONFIG")
	t.Setenv("RUNE_TARGET_URL", "https://from-env.example")
	t.Setenv("RUNE_TARGET_USERNAME", "envuser")
	t.Setenv("RUNE_TARGET_PASSWORD", "envpass")
	t.Setenv("RUNE_LOG_LEVEL", "info")

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	BindFlags(fs)
	if err := fs.Parse([]string{
		"--target-url", "https://from-flag.example",
		"--log-level", "error",
	}); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(fs)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Target.URL != "https://from-flag.example" {
		t.Fatalf("target.url=%q", cfg.Target.URL)
	}
	if cfg.LogLevel != "error" {
		t.Fatalf("log_level=%q", cfg.LogLevel)
	}
	if cfg.Target.Username != "envuser" {
		t.Fatalf("target.username=%q", cfg.Target.Username)
	}
}

func TestUnsetFlagDoesNotOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	content := `{
  "target": {
    "url": "https://from-file.example",
    "username": "fileuser",
    "password": "filepass"
  },
  "listen_address": ":9090"
}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUNE_CONFIG", path)
	unsetRuneEnv(t, "RUNE_TARGET_URL", "RUNE_TARGET_USERNAME", "RUNE_TARGET_PASSWORD", "RUNE_LISTEN_ADDRESS")

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	BindFlags(fs)
	// Parse with no flags set — empty flag defaults must not win.
	if err := fs.Parse(nil); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(fs)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddress != ":9090" {
		t.Fatalf("listen_address=%q want :9090 from JSON", cfg.ListenAddress)
	}
}

func TestMissingConfigFile(t *testing.T) {
	t.Setenv("RUNE_CONFIG", filepath.Join(t.TempDir(), "missing.json"))
	t.Setenv("RUNE_TARGET_URL", "https://x")
	t.Setenv("RUNE_TARGET_USERNAME", "u")
	t.Setenv("RUNE_TARGET_PASSWORD", "p")

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	BindFlags(fs)
	_, err := Load(fs)
	if err == nil {
		t.Fatal("expected error for missing config")
	}
}

func TestUnknownCollector(t *testing.T) {
	unsetRuneEnv(t, "RUNE_CONFIG")
	t.Setenv("RUNE_TARGET_URL", "https://x")
	t.Setenv("RUNE_TARGET_USERNAME", "u")
	t.Setenv("RUNE_TARGET_PASSWORD", "p")
	t.Setenv("RUNE_COLLECTORS", "system,nope")

	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	BindFlags(fs)
	_, err := Load(fs)
	if err == nil {
		t.Fatal("expected unknown collector error")
	}
}

func unsetRuneEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		prev, had := os.LookupEnv(k)
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unset %s: %v", k, err)
		}
		if had {
			t.Cleanup(func() { _ = os.Setenv(k, prev) })
		} else {
			t.Cleanup(func() { _ = os.Unsetenv(k) })
		}
	}
}
