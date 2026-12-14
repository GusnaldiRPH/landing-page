package config

import "testing"

func TestLoadDefault(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SESSION_SECRET", "")
	t.Setenv("VERCEL", "")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want %q", cfg.Port, "8080")
	}
	if cfg.DatabaseURL != "" {
		t.Errorf("DatabaseURL = %q, want kosong", cfg.DatabaseURL)
	}
	if !cfg.UsesDefaultSessionSecret() {
		t.Errorf("SessionSecret = %q, want nilai bawaan lokal", cfg.SessionSecret)
	}
	if cfg.HasDatabase() {
		t.Error("HasDatabase() = true, want false")
	}
	if cfg.IsVercel {
		t.Error("IsVercel = true, want false")
	}
}

func TestLoadFromEnvironment(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/kedai")
	t.Setenv("SESSION_SECRET", "rahasia-lokal")
	t.Setenv("VERCEL", "1")

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("Port = %q, want %q", cfg.Port, "9090")
	}
	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/kedai" {
		t.Errorf("DatabaseURL = %q tidak sesuai environment", cfg.DatabaseURL)
	}
	if cfg.UsesDefaultSessionSecret() {
		t.Error("UsesDefaultSessionSecret() = true, want false")
	}
	if !cfg.HasDatabase() {
		t.Error("HasDatabase() = false, want true")
	}
	if !cfg.IsVercel {
		t.Error("IsVercel = false, want true")
	}
}
