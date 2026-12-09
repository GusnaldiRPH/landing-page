package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Membaca file langsung dari folder proyek (jalankan `go run .` dari folder ini).
//
//go:embed web
var embedded embed.FS

// loadFS memakai file di dalam binary (untuk Vercel/produksi).
// Kalau embed kosong (misalnya saat latihan lokal), baca langsung dari folder.
func loadFS() fs.FS {
	if _, err := fs.Stat(embedded, "web/templates/index.html"); err == nil {
		return embedded
	}
	return os.DirFS(".")
}

var content = loadFS()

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
	Image       string
}

type Stat struct {
	Value string
	Label string
}

type Review struct {
	Name   string
	Source string
	Rating int
	Quote  string
}

type ContactLink struct {
	Label string
	Href  template.URL
}

type Page struct {
	Title       string
	Description string
	Year        int
	Nav         []NavItem
	Stats       []Stat
	Menu        []MenuItem
	Reviews     []Review
	Address     []string
	Hours       []string
	Contacts    []ContactLink
	WhatsApp    string
	MapsURL     string
	MapsEmbed   string
	Email       string
}

func newPage() Page {
	address := []string{"Jl. Melati Kecil No. 18", "Yogyakarta, 55281"}
	mapsQuery := url.QueryEscape(strings.Join(address, ", "))

	return Page{
		Title:       "Kedai Rimbun — Secangkir kopi, seribu cerita",
		Description: "Kedai kopi lokal di Yogyakarta. Kopi Nusantara, percakapan hangat, tanpa terburu-buru.",
		Year:        time.Now().Year(),
		Nav: []NavItem{
			{"Beranda", "#beranda"},
			{"Cerita Kami", "#cerita"},
			{"Menu", "#menu"},
			{"Ulasan", "#ulasan"},
			{"Kontak", "#kontak"},
		},
		Stats: []Stat{
			{"6+", "Tahun bercerita"},
			{"12", "Petani mitra"},
			{"8", "Asal biji kopi"},
		},
		Menu: []MenuItem{
			{"01", "Kopi Susu Kampung", "Espresso house blend, susu segar, dan gula aren pilihan dari lereng Menoreh.", "22K", "Paling Laris", "/static/img/MenuItem/kopsu.jpg"},
			{"02", "Kopi Saring Lereng", "Biji arabika pilihan, diseduh manual untuk rasa bersih, manis, dan berkarakter.", "25K", "Pilihan Barista", "/static/img/MenuItem/Kopi Saring Lereng.jpg"},
			{"03", "Tubruk Rempah", "Kopi robusta diseduh tradisional dengan sentuhan kayu manis dan cengkih.", "18K", "Khas Kedai", "/static/img/MenuItem/Tubruk Rempah.jpg"},
			{"04", "Caffè Latte", "Espresso lembut dengan susu steamed dan lapisan busa halus.", "24K", "Klasik", "/static/img/MenuItem/latte.jpg"},
			{"05", "Pisang Goreng Kampung", "Pisang kepok hangat dengan taburan kelapa sangrai dan gula semut.", "20K", "Teman Ngopi", "/static/img/MenuItem/pisang goreng.jpg"},
			{"06", "Martabak Manis", "Martabak lembut dengan isian kacang dan cokelat, dipotong hangat.", "28K", "Favorit Malam", "/static/img/MenuItem/Martabak.jpg"},
			{"07", "Pukis Tradisional", "Kue pukis hangat yang lembut dengan aroma santan yang khas.", "15K", "Camilan", "/static/img/MenuItem/Pukis.jpg"},
			{"08", "Tahu Kress", "Tahu goreng renyah dengan sambal kecap segar.", "16K", "Gurih", "/static/img/MenuItem/TahuKress.jpg"},
		},
		Reviews: []Review{
			{"Ashley R.", "Yelp", 5, "Setelah dengar cerita sahabatku tentang tempat ini, akhirnya aku mampir juga. Kopi susu kampungnya hangat, gula arennya pas, dan suasananya bikin betah duduk lama. Aku sudah pasti akan kembali minggu depan!"},
			{"Bagas P.", "Google", 5, "Tempat paling nyaman untuk bekerja sambil ngopi di sudut kota. Wifi kencang, baristanya ramah, dan tubruk rempahnya benar-benar khas. Rasanya seperti pulang ke rumah nenek."},
			{"Sinta M.", "Yelp", 5, "Pisang goreng kampungnya juara, ditemani kopi saring lereng yang bersih dan manis alami. Harga bersahabat, porsi jujur, dan pelayanannya tulus. Langganan baru!"},
			{"Dimas A.", "Google", 5, "Aku datang untuk kopi, tapi pulang membawa cerita. Pak Damar sempat bercerita soal biji dari Temanggung, dan itu membuat setiap tegukan terasa lebih berarti. Wajib dicoba."},
			{"Nadia K.", "Yelp", 5, "Interiornya hangat, lampunya lembut, dan musiknya tidak berisik. Cocok untuk mengobrol panjang atau sekadar menyendiri dengan buku. Kopinya konsisten enak setiap kali datang."},
		},
		Address: address,
		Hours:   []string{"Senin — Minggu", "07.00 — 22.00 WIB"},
		Contacts: []ContactLink{
			{Label: "+62 812 3456 7890", Href: template.URL("tel:+6281234567890")},
			{Label: "halo@kedairimbun.id", Href: template.URL("mailto:halo@kedairimbun.id")},
		},
		WhatsApp:  "https://wa.me/6281234567890?text=Halo%20Kedai%20Rimbun",
		MapsURL:   "https://www.google.com/maps/dir/?api=1&destination=" + mapsQuery,
		MapsEmbed: "https://www.google.com/maps?q=" + mapsQuery + "&z=16&output=embed",
		Email:     "mailto:halo@kedairimbun.id",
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
	tmpl, err := template.New("index.html").Funcs(template.FuncMap{
		"seq": func(n int) []int {
			out := make([]int, 0, n)
			for i := 1; i <= n; i++ {
				out = append(out, i)
			}
			return out
		},
	}).ParseFS(content, "web/templates/*.html")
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
