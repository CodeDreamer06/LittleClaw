package config

import "testing"

func TestApplyDefaultsAndProviderProfile(t *testing.T) {
	cfg := Config{}
	cfg.ApplyDefaults()

	if cfg.Provider != "openai" {
		t.Fatalf("expected default provider, got %q", cfg.Provider)
	}
	profile := cfg.ProviderProfile("openai")
	if profile.BaseURL == "" {
		t.Fatal("expected default base url")
	}
	if profile.DefaultModel == "" {
		t.Fatal("expected default model")
	}
}
