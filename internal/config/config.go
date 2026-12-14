package config

import (
	"fmt"
	"os"
)

const (
	// defaultSessionSecret hanya dipakai untuk pengembangan lokal. Di produksi
	// SESSION_SECRET wajib diisi lewat environment.
	defaultSessionSecret = "dev-only-ganti-di-produksi"

	// placeholderSessionSecret adalah nilai contoh di .env.example yang tidak
	// boleh dipakai di produksi.
	placeholderSessionSecret = "ubah-dengan-string-acak-minimal-32-karakter"

	minSessionSecretLength = 32
)

// Config adalah konfigurasi aplikasi yang dibaca dari environment.
type Config struct {
	Port          string
	DatabaseURL   string
	SessionSecret string
	IsVercel      bool
}

// Load membaca konfigurasi dari environment dengan nilai bawaan aman untuk lokal.
func Load() Config {
	return Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		SessionSecret: getenv("SESSION_SECRET", defaultSessionSecret),
		IsVercel:      os.Getenv("VERCEL") != "",
	}
}

// HasDatabase menandakan apakah DATABASE_URL tersedia.
func (c Config) HasDatabase() bool {
	return c.DatabaseURL != ""
}

// UsesDefaultSessionSecret menandakan SESSION_SECRET belum diisi dari environment.
func (c Config) UsesDefaultSessionSecret() bool {
	return c.SessionSecret == defaultSessionSecret
}

// Validate menolak konfigurasi tidak aman saat aplikasi berjalan di produksi.
// Di lokal nilai bawaan tetap diperbolehkan agar mudah dipakai untuk latihan.
func (c Config) Validate() error {
	if !c.IsVercel {
		return nil
	}
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL wajib diisi di produksi")
	}
	if c.SessionSecret == defaultSessionSecret || c.SessionSecret == placeholderSessionSecret {
		return fmt.Errorf("SESSION_SECRET wajib diisi dengan nilai acak di produksi")
	}
	if len(c.SessionSecret) < minSessionSecretLength {
		return fmt.Errorf("SESSION_SECRET minimal %d karakter di produksi", minSessionSecretLength)
	}
	return nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}