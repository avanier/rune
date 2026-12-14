package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	envPrefix       = "RUNE"
	DefaultVersion  = "200.15.6.212.27"
	defaultInterval = 5 * time.Minute
	defaultTimeout  = 2 * time.Minute
)

// DefaultCollectors are enabled when collectors is unset.
var DefaultCollectors = []string{"system", "ap", "radio", "vap", "client"}

// Target is the Unleashed controller rune scrapes.
type Target struct {
	URL      string
	Username string
	Password string
}

// Config holds runtime configuration for rune.
type Config struct {
	ConfigPath         string
	ListenAddress      string
	Target             Target
	TLSInsecure        bool
	ScrapeInterval     time.Duration
	ScrapeTimeout      time.Duration
	Collectors         []string
	ExpectedVersion    string
	AllowOtherVersions bool
	LogLevel           string
	LogFormat          string
}

// BindFlags registers configuration flags on the given flag set.
// Flag defaults are empty so they do not hide JSON or environment values.
func BindFlags(fs *pflag.FlagSet) {
	fs.String("config", "", "Path to JSON config file (also RUNE_CONFIG)")
	fs.String("listen-address", "", "HTTP listen address")
	fs.String("target-url", "", "Unleashed controller base URL")
	fs.String("target-username", "", "Unleashed username")
	fs.String("target-password", "", "Unleashed password")
	fs.Bool("tls-insecure", false, "Skip TLS certificate verification for the target")
	fs.String("scrape-interval", "", "Background poll interval (e.g. 5m)")
	fs.String("scrape-timeout", "", "Per-poll timeout (e.g. 2m)")
	fs.StringSlice("collectors", nil, "Enabled collectors: system,ap,radio,vap,client")
	fs.String("expected-version", "", "Required Unleashed firmware version")
	fs.Bool("allow-other-versions", false, "Allow firmware other than expected-version")
	fs.String("log-level", "", "Log level (trace, debug, info, warn, error)")
	fs.String("log-format", "", "Log format (json or console)")
}

// Load reads configuration from JSON, environment, and explicitly set flags.
// Precedence: changed flag > environment > JSON file > built-in defaults.
func Load(fs *pflag.FlagSet) (Config, error) {
	v := viper.New()
	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()
	bindTargetEnv(v)

	setDefaults(v)

	configPath := resolveConfigPath(fs, v)
	if configPath != "" {
		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("read config %q: %w", configPath, err)
		}
	}

	applyChangedFlags(fs, v)

	interval, err := parseDuration(v.GetString("scrape_interval"), defaultInterval)
	if err != nil {
		return Config{}, fmt.Errorf("scrape_interval: %w", err)
	}
	timeout, err := parseDuration(v.GetString("scrape_timeout"), defaultTimeout)
	if err != nil {
		return Config{}, fmt.Errorf("scrape_timeout: %w", err)
	}

	collectors := v.GetStringSlice("collectors")
	if len(collectors) == 0 {
		collectors = append([]string(nil), DefaultCollectors...)
	}
	collectors = normalizeCollectors(collectors)

	cfg := Config{
		ConfigPath:    configPath,
		ListenAddress: v.GetString("listen_address"),
		Target: Target{
			URL:      strings.TrimRight(v.GetString("target.url"), "/"),
			Username: v.GetString("target.username"),
			Password: v.GetString("target.password"),
		},
		TLSInsecure:        v.GetBool("tls_insecure"),
		ScrapeInterval:     interval,
		ScrapeTimeout:      timeout,
		Collectors:         collectors,
		ExpectedVersion:    v.GetString("expected_version"),
		AllowOtherVersions: v.GetBool("allow_other_versions"),
		LogLevel:           v.GetString("log_level"),
		LogFormat:          v.GetString("log_format"),
	}

	if cfg.ListenAddress == "" {
		cfg.ListenAddress = ":8080"
	}
	if cfg.ExpectedVersion == "" {
		cfg.ExpectedVersion = DefaultVersion
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}
	if cfg.LogFormat == "" {
		cfg.LogFormat = "json"
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks required fields and known collector names.
func (c Config) Validate() error {
	if c.Target.URL == "" {
		return fmt.Errorf("target.url is required")
	}
	if c.Target.Username == "" {
		return fmt.Errorf("target.username is required")
	}
	if c.Target.Password == "" {
		return fmt.Errorf("target.password is required")
	}
	if c.ScrapeInterval <= 0 {
		return fmt.Errorf("scrape_interval must be positive")
	}
	if c.ScrapeTimeout <= 0 {
		return fmt.Errorf("scrape_timeout must be positive")
	}
	known := map[string]struct{}{
		"system": {}, "ap": {}, "radio": {}, "vap": {}, "client": {},
	}
	for _, name := range c.Collectors {
		if _, ok := known[name]; !ok {
			return fmt.Errorf("unknown collector %q", name)
		}
	}
	return nil
}

// HasCollector reports whether name is enabled.
func (c Config) HasCollector(name string) bool {
	for _, n := range c.Collectors {
		if n == name {
			return true
		}
	}
	return false
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("listen_address", ":8080")
	v.SetDefault("tls_insecure", false)
	v.SetDefault("scrape_interval", "5m")
	v.SetDefault("scrape_timeout", "2m")
	v.SetDefault("expected_version", DefaultVersion)
	v.SetDefault("allow_other_versions", false)
	v.SetDefault("log_level", "info")
	v.SetDefault("log_format", "json")
}

// bindTargetEnv maps nested target.* keys to RUNE_TARGET_* explicitly.
// AutomaticEnv alone is unreliable for dotted keys across viper versions.
func bindTargetEnv(v *viper.Viper) {
	_ = v.BindEnv("target.url", "RUNE_TARGET_URL")
	_ = v.BindEnv("target.username", "RUNE_TARGET_USERNAME")
	_ = v.BindEnv("target.password", "RUNE_TARGET_PASSWORD")
}

func resolveConfigPath(fs *pflag.FlagSet, v *viper.Viper) string {
	if fs != nil {
		if f := fs.Lookup("config"); f != nil && f.Changed {
			return f.Value.String()
		}
	}
	if p := os.Getenv("RUNE_CONFIG"); p != "" {
		return p
	}
	return v.GetString("config")
}

func applyChangedFlags(fs *pflag.FlagSet, v *viper.Viper) {
	if fs == nil {
		return
	}
	mapping := map[string]string{
		"listen-address":       "listen_address",
		"target-url":           "target.url",
		"target-username":      "target.username",
		"target-password":      "target.password",
		"tls-insecure":         "tls_insecure",
		"scrape-interval":      "scrape_interval",
		"scrape-timeout":       "scrape_timeout",
		"collectors":           "collectors",
		"expected-version":     "expected_version",
		"allow-other-versions": "allow_other_versions",
		"log-level":            "log_level",
		"log-format":           "log_format",
	}
	fs.Visit(func(f *pflag.Flag) {
		key, ok := mapping[f.Name]
		if !ok {
			return
		}
		switch f.Value.Type() {
		case "bool":
			v.Set(key, f.Value.String() == "true")
		case "stringSlice":
			v.Set(key, splitCollectors(f.Value.String()))
		default:
			v.Set(key, f.Value.String())
		}
	})
}

func parseDuration(s string, fallback time.Duration) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, err
	}
	return d, nil
}

func normalizeCollectors(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, raw := range in {
		for _, part := range strings.Split(raw, ",") {
			name := strings.ToLower(strings.TrimSpace(part))
			if name == "" {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			out = append(out, name)
		}
	}
	return out
}

func splitCollectors(s string) []string {
	s = strings.Trim(s, "[]")
	return normalizeCollectors([]string{s})
}
