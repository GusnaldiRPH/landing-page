package config

import "os"

// defaultSessionSecret hanya dipakai untuk pengembangan lokal. Di produksi
// SESSION_SECRET wajib diisi lewat environment.
const defaultSessionSecret = "dev-only-ganti-di-produksi"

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

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
