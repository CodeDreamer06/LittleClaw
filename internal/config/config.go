package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Provider         string                     `json:"provider"`
	Model            string                     `json:"model"`
	Theme            string                     `json:"theme"`
	SessionDir       string                     `json:"session_dir"`
	ToolsTimeoutSecs int                        `json:"tools_timeout_secs"`
	Providers        map[string]ProviderProfile `json:"providers"`
}

type ProviderProfile struct {
	APIKey       string `json:"api_key"`
	BaseURL      string `json:"base_url"`
	DefaultModel string `json:"default_model"`
}

func Default() Config {
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	root := filepath.Join(base, "littleclaw")
	return Config{
		Provider:         "openai",
		Model:            "gpt-4.1-mini",
		Theme:            "claw",
		SessionDir:       filepath.Join(root, "sessions"),
		ToolsTimeoutSecs: 120,
		Providers: map[string]ProviderProfile{
			"openai": {
				BaseURL:      "https://api.openai.com/v1/chat/completions",
				DefaultModel: "gpt-4.1-mini",
			},
		},
	}
}

func Load() (Config, error) {
	cfg := Default()
	base, err := os.UserConfigDir()
	if err != nil {
		return cfg, err
	}
	root := filepath.Join(base, "littleclaw")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return cfg, err
	}
	path := filepath.Join(root, "config.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return cfg, Save(cfg)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}
	cfg.ApplyDefaults()
	if err := os.MkdirAll(cfg.SessionDir, 0o755); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (c *Config) ApplyDefaults() {
	defaults := Default()
	if c.Provider == "" {
		c.Provider = defaults.Provider
	}
	if c.Model == "" {
		c.Model = defaults.Model
	}
	if c.Theme == "" {
		c.Theme = defaults.Theme
	}
	if c.SessionDir == "" {
		c.SessionDir = defaults.SessionDir
	}
	if c.ToolsTimeoutSecs == 0 {
		c.ToolsTimeoutSecs = defaults.ToolsTimeoutSecs
	}
	if c.Providers == nil {
		c.Providers = defaults.Providers
	}
	for name, profile := range defaults.Providers {
		current := c.Providers[name]
		if current.BaseURL == "" {
			current.BaseURL = profile.BaseURL
		}
		if current.DefaultModel == "" {
			current.DefaultModel = profile.DefaultModel
		}
		c.Providers[name] = current
	}
}

func (c Config) ProviderProfile(name string) ProviderProfile {
	c.ApplyDefaults()
	profile := c.Providers[name]
	if profile.DefaultModel == "" {
		profile.DefaultModel = c.Model
	}
	return profile
}

func Save(cfg Config) error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	root := filepath.Join(base, "littleclaw")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.SessionDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "config.json"), data, 0o644)
}
