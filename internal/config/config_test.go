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

func TestValidateProduksi(t *testing.T) {
	const dbURL = "postgresql://user:pass@localhost:5432/kedai"
	const secretOK = "0123456789abcdef0123456789abcdef"

	tests := []struct {
		name    string
		secret  string
		dbURL   string
		wantErr bool
	}{
		{name: "secret default ditolak", secret: defaultSessionSecret, dbURL: dbURL, wantErr: true},
		{name: "secret placeholder ditolak", secret: placeholderSessionSecret, dbURL: dbURL, wantErr: true},
		{name: "secret terlalu pendek ditolak", secret: "pendek", dbURL: dbURL, wantErr: true},
		{name: "database url kosong ditolak", secret: secretOK, dbURL: "", wantErr: true},
		{name: "konfigurasi lengkap diterima", secret: secretOK, dbURL: dbURL, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				SessionSecret: tt.secret,
				DatabaseURL:   tt.dbURL,
				IsVercel:      true,
			}
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateLokalMengizinkanDefault(t *testing.T) {
	cfg := Config{SessionSecret: defaultSessionSecret}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() lokal error = %v, want nil", err)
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