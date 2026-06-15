package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Config holds application configuration.
type Config struct {
	Schedule       string            `mapstructure:"schedule"`
	StatePath      string            `mapstructure:"state_path"`
	Provider       string            `mapstructure:"provider"`
	AWSRegion      string            `mapstructure:"aws_region"`
	AWSProfile     string            `mapstructure:"aws_profile"`
	ReportDir      string            `mapstructure:"report_dir"`
	ReportFormats  []string          `mapstructure:"report_formats"`
	DetectExtra    bool              `mapstructure:"detect_extra"`
	FailOnDrift    bool              `mapstructure:"fail_on_drift"`
	Verbose        bool              `mapstructure:"verbose"`
	IgnoreAttrs    map[string][]string `mapstructure:"ignore_attributes"`
	SeverityRules  map[string]string `mapstructure:"severity"`
	Concurrency    int               `mapstructure:"concurrency"`
}

// DefaultConfig returns defaults.
func DefaultConfig() Config {
	return Config{
		Provider:      "aws",
		ReportFormats: []string{"json", "cli"},
		FailOnDrift:   true,
		Concurrency:   10,
		SeverityRules: map[string]string{
			"instance_type": "critical",
			"cidr_block":    "critical",
		},
	}
}

// Load reads configuration from file and environment.
func Load(path string) (Config, error) {
	cfg := DefaultConfig()
	v := viper.New()
	v.SetConfigType("yaml")
	v.SetEnvPrefix("DRIFT")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("provider", cfg.Provider)
	v.SetDefault("fail_on_drift", cfg.FailOnDrift)
	v.SetDefault("concurrency", cfg.Concurrency)
	v.SetDefault("report_formats", cfg.ReportFormats)

	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return cfg, err
		}
	}

	if err := v.Unmarshal(&cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
