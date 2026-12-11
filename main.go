package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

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
	content := loadFS()

	staticFS, err := fs.Sub(content, "web/static")
	if err != nil {
		log.Fatalf("gagal membuka folder static: %v", err)
	}

	// Mode release secara default agar aman dan tidak mencetak log debug di produksi.
	// Bisa dioverride lewat GIN_MODE (debug/test/release).
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router, err := router.New(content, staticFS)
	if err != nil {
		log.Fatalf("gagal merakit router: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Kedai Rimbun jalan di http://localhost:%s", port)
	log.Fatal(srv.ListenAndServe())
}
