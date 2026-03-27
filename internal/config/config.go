package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Provider         string `json:"provider"`
	Model            string `json:"model"`
	Theme            string `json:"theme"`
	SessionDir       string `json:"session_dir"`
	ToolsTimeoutSecs int    `json:"tools_timeout_secs"`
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
	if err := os.MkdirAll(cfg.SessionDir, 0o755); err != nil {
		return cfg, err
	}
	return cfg, nil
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
