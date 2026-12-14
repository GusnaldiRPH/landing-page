package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnvMengisiEnvKosong(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	isi := "# komentar\n\nPORT=9099\nDATABASE_URL=\"postgres://contoh\"\nSESSION_SECRET='rahasia'\nexport TANPA_NILAI=\n"
	if err := os.WriteFile(path, []byte(isi), 0o600); err != nil {
		t.Fatalf("tulis file = %v", err)
	}

	for _, key := range []string{"PORT", "DATABASE_URL", "SESSION_SECRET", "TANPA_NILAI"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s = %v", key, err)
		}
	}

	if err := LoadDotEnv(path); err != nil {
		t.Fatalf("LoadDotEnv = %v", err)
	}

	if got := os.Getenv("PORT"); got != "9099" {
		t.Errorf("PORT = %q, want 9099", got)
	}
	if got := os.Getenv("DATABASE_URL"); got != "postgres://contoh" {
		t.Errorf("DATABASE_URL = %q, want tanpa kutip", got)
	}
	if got := os.Getenv("SESSION_SECRET"); got != "rahasia" {
		t.Errorf("SESSION_SECRET = %q, want rahasia", got)
	}
}

func TestLoadDotEnvTidakMenimpaEnvAda(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("PORT=1234\n"), 0o600); err != nil {
		t.Fatalf("tulis file = %v", err)
	}

	t.Setenv("PORT", "5555")
	if err := LoadDotEnv(path); err != nil {
		t.Fatalf("LoadDotEnv = %v", err)
	}

	if got := os.Getenv("PORT"); got != "5555" {
		t.Errorf("PORT = %q, want tetap 5555", got)
	}
}

func TestLoadDotEnvFileTidakAda(t *testing.T) {
	if err := LoadDotEnv(filepath.Join(t.TempDir(), ".env")); err != nil {
		t.Fatalf("LoadDotEnv file hilang = %v, want nil", err)
	}
}
