package main

import (
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)


// Membaca file langsung dari folder proyek (jalankan `go run .` dari folder ini).
var content fs.FS = os.DirFS(".")

// ===== Data halaman (diisi dari Go, dirender oleh template) =====

type NavItem struct {
	Label string
	Href  string
}

type MenuItem struct {
	Number      string
	Name        string
	Description string
	Price       string
	Tag         string
}

type Stat struct {
	Value string
	Label string
}

type Page struct {
	Title       string
	Description string
	Year        int
	Nav         []NavItem
	Stats       []Stat
	Menu        []MenuItem
	Address     []string
	Hours       []string
	Contact     []string
	WhatsApp    string
	MapsURL     string
	Email       string
}

func newPage() Page {
	return Page{
		Title:       "Kedai Rimbun — Secangkir kopi, seribu cerita",
		Description: "Kedai kopi lokal di Yogyakarta. Kopi Nusantara, percakapan hangat, tanpa terburu-buru.",
		Year:        time.Now().Year(),
		Nav: []NavItem{
			{"Beranda", "#beranda"},
			{"Cerita Kami", "#cerita"},
			{"Menu", "#menu"},
			{"Kontak", "#kontak"},
		},
		Stats: []Stat{
			{"6+", "Tahun bercerita"},
			{"12", "Petani mitra"},
			{"8", "Asal biji kopi"},
		},
		Menu: []MenuItem{
			{"01", "Kopi Susu Kampung", "Espresso house blend, susu segar, dan gula aren pilihan dari lereng Menoreh.", "22K", "Paling Laris"},
			{"02", "Tubruk Rempah", "Kopi robusta diseduh tradisional dengan sentuhan kayu manis dan cengkih.", "18K", "Khas Kedai"},
			{"03", "Kopi Saring Lereng", "Biji arabika pilihan, diseduh manual untuk rasa bersih, manis, dan berkarakter.", "25K", "Pilihan Barista"},
			{"04", "Pisang Goreng Kampung", "Pisang kepok hangat dengan taburan kelapa sangrai dan gula semut.", "20K", "Teman Ngopi"},
		},
		Address:  []string{"Jl. Melati Kecil No. 18", "Yogyakarta, 55281"},
		Hours:    []string{"Senin — Minggu", "07.00 — 22.00 WIB"},
		Contact:  []string{"+62 812 3456 7890", "halo@kedairimbun.id"},
		WhatsApp: "https://wa.me/6281234567890?text=Halo%20Kedai%20Rimbun",
		MapsURL:  "https://maps.google.com/?q=Yogyakarta",
		Email:    "mailto:halo@kedairimbun.id",
	}
}

// ===== Middleware =====

// securityHeaders menambahkan header keamanan dasar ke semua respons.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// logRequests mencatat metode, path, dan lama pemrosesan tiap request.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mulai := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(mulai).Round(time.Microsecond))
	})
}

// cacheStatic memberi cache 1 jam untuk file statis (css, js, gambar).
func cacheStatic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		next.ServeHTTP(w, r)
	})
}

func main() {
	// Template di-embed ke dalam binary, jadi tidak perlu membawa folder web/ saat deploy.
	tmpl, err := template.ParseFS(content, "web/templates/*.html")
	if err != nil {
		log.Fatalf("gagal memuat template: %v", err)
	}

	staticFS, err := fs.Sub(content, "web/static")
	if err != nil {
		log.Fatalf("gagal membuka folder static: %v", err)
	}

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheStatic(http.FileServer(http.FS(staticFS)))))

	// "GET /{$}" hanya cocok untuk path "/" persis; path lain jatuh ke 404.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "index.html", newPage()); err != nil {
			log.Printf("gagal render: %v", err)
			http.Error(w, "terjadi kesalahan pada server", http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           logRequests(securityHeaders(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Kedai Rimbun jalan di http://localhost:%s", port)
	log.Fatal(srv.ListenAndServe())
}