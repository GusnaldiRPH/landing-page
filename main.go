package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/config"
	"landing-page-pkl/internal/database"
	"landing-page-pkl/internal/router"
)

// Aset web di-embed ke dalam binary agar tidak perlu membawa folder web/ saat deploy.
//
//go:embed web
var embedded embed.FS

// loadFS memakai file di dalam binary (untuk Vercel/produksi).
// Kalau embed kosong (misalnya saat latihan lokal), baca langsung dari folder.
func loadFS() fs.FS {
	if _, err := fs.Stat(embedded, "web/templates/public/index.html"); err == nil {
		return embedded
	}
	return os.DirFS(".")
}

func main() {
	if err := config.LoadDotEnv(".env"); err != nil {
		log.Printf("gagal membaca .env: %v", err)
	}

	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("konfigurasi tidak valid: %v", err)
	}

	content := loadFS()

	staticFS, err := fs.Sub(content, "web/static")
	if err != nil {
		log.Fatalf("gagal membuka folder static: %v", err)
	}

	// Mode release di Vercel, dan secara default di lokal agar log debug tidak bocor.
	// GIN_MODE tetap bisa dipakai untuk pengembangan lokal.
	if cfg.IsVercel || os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	if cfg.UsesDefaultSessionSecret() {
		log.Println("PERINGATAN: SESSION_SECRET default dipakai; aman untuk lokal, jangan untuk produksi")
	}

	db, err := database.Open(context.Background(), cfg.DatabaseURL)
	if err != nil {
		// Di produksi, database yang rusak harus menghentikan aplikasi,
		// bukan diam-diam jatuh ke staf demo.
		if cfg.IsVercel {
			log.Fatalf("database wajib tersedia di produksi: %v", err)
		}
		log.Printf("database dinonaktifkan: %v", err)
		db = nil
	} else if db == nil {
		log.Println("DATABASE_URL kosong; fitur database dinonaktifkan")
	} else if cfg.IsVercel {
		// Di produksi pool dipertahankan; gangguan DB harus terlihat, bukan
		// diam-diam jatuh ke staf demo.
		defer db.Close()
		log.Println("pool database dibuat; status koneksi dicek di /healthz")
	} else {
		// Di lokal, cek koneksi sekali agar .env yang belum benar tidak membuat
		// layar login mati. Bila tak terjangkau, pakai staf demo in-memory.
		pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		pingErr := db.Ping(pingCtx)
		cancel()

		if pingErr != nil {
			log.Printf("database lokal tidak dapat dihubungi (%v); memakai staf demo in-memory", pingErr)
			db.Close()
			db = nil
		} else {
			defer db.Close()
			log.Println("database lokal terhubung")
		}
	}

	engine, err := router.New(content, staticFS, db, cfg)
	if err != nil {
		log.Fatalf("gagal merakit router: %v", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Kedai Rimbun jalan di http://localhost:%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}