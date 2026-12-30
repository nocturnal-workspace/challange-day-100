package config

import "testing"

func TestLoadDefaultsToLocalhost(t *testing.T) {
	t.Setenv("HOST", "")
	t.Setenv("PORT", "")
	t.Setenv("IBADAH_ENABLED", "")

	cfg := Load()
	if cfg.Host != "127.0.0.1" {
		t.Fatalf("Host = %q, want %q", cfg.Host, "127.0.0.1")
	}
	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want %q", cfg.Port, "8080")
	}
}

func TestLoadUsesConfiguredHost(t *testing.T) {
	t.Setenv("HOST", "0.0.0.0")

	cfg := Load()
	if cfg.Host != "0.0.0.0" {
		t.Fatalf("Host = %q, want %q", cfg.Host, "0.0.0.0")
	}
}
