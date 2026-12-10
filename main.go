package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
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

type StoryItem struct {
	Period      string
	Title       string
	Description string
	Image       string
	Alt         string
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

type OpeningHour struct {
	Day     string
	Open    int
	Close   int
	IsToday bool
}

func (h OpeningHour) OpenLabel() string {
	return formatClock(h.Open)
}

func (h OpeningHour) CloseLabel() string {
	return formatClock(h.Close)
}

type OpenStatus struct {
	IsOpen bool   `json:"is_open"`
	Tone   string `json:"tone"`
	Label  string `json:"label"`
}

var wib = time.FixedZone("WIB", 7*60*60)

var openingHours = []OpeningHour{
	{Day: "Senin", Open: 7 * 60, Close: 22 * 60},
	{Day: "Selasa", Open: 7 * 60, Close: 22 * 60},
	{Day: "Rabu", Open: 7 * 60, Close: 22 * 60},
	{Day: "Kamis", Open: 7 * 60, Close: 22 * 60},
	{Day: "Jumat", Open: 7 * 60, Close: 22 * 60},
	{Day: "Sabtu", Open: 7 * 60, Close: 22 * 60},
	{Day: "Minggu", Open: 7 * 60, Close: 22 * 60},
}

type Page struct {
	Title       string
	Description string
	Year        int
	Nav         []NavItem
	Stats       []Stat
	Story       []StoryItem
	Menu        []MenuItem
	Reviews     []Review
	Address     []string
	Hours       []OpeningHour
	Status      OpenStatus
	Contacts    []ContactLink
	WhatsApp    string
	MapsURL     string
	MapsEmbed   string
	Email       string
	Instagram   string
	TikTok      string
	Facebook    string
	Patokan     string
	Parkir      string
}

func formatClock(minutes int) string {
	return fmt.Sprintf("%02d.%02d", minutes/60, minutes%60)
}

func buildOpeningHours(now time.Time) []OpeningHour {
	now = now.In(wib)
	todayIdx := (int(now.Weekday()) + 6) % 7
	hours := make([]OpeningHour, len(openingHours))
	copy(hours, openingHours)
	if todayIdx >= 0 && todayIdx < len(hours) {
		hours[todayIdx].IsToday = true
	}
	return hours
}

func openStatus(now time.Time, hours []OpeningHour) OpenStatus {
	if len(hours) == 0 {
		return OpenStatus{IsOpen: false, Tone: "closed", Label: "Tutup"}
	}
	now = now.In(wib)
	todayIdx := (int(now.Weekday()) + 6) % len(hours)
	today := hours[todayIdx]
	minutes := now.Hour()*60 + now.Minute()

	if minutes < today.Open {
		return OpenStatus{
			IsOpen: false,
			Tone:   "closed",
			Label:  fmt.Sprintf("Tutup · buka %s", formatClock(today.Open)),
		}
	}
	if minutes < today.Close {
		return OpenStatus{
			IsOpen: true,
			Tone:   "open",
			Label:  fmt.Sprintf("Buka sekarang · tutup %s", formatClock(today.Close)),
		}
	}
	tomorrow := hours[(todayIdx+1)%len(hours)]
	return OpenStatus{
		IsOpen: false,
		Tone:   "closed",
		Label:  fmt.Sprintf("Tutup · buka besok %s", formatClock(tomorrow.Open)),
	}
}

func newPage() Page {
	now := time.Now().In(wib)
	hours := buildOpeningHours(now)
	status := openStatus(now, hours)
	address := []string{"Jl. Melati Kecil No. 18", "Yogyakarta, 55281"}
	mapsQuery := url.QueryEscape(strings.Join(address, ", "))

	return Page{
		Title:       "Kedai Rimbun — Secangkir kopi, seribu cerita",
		Description: "Kedai kopi lokal di Yogyakarta. Kopi Nusantara, percakapan hangat, tanpa terburu-buru.",
		Year:        now.Year(),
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
		Story: []StoryItem{
			{
				Period:      "2018",
				Title:       "Meja Kayu di Teras Rumah",
				Description: "Bermula dari meja kayu sederhana di teras rumah Pak Damar, menyeduh kopi Temanggung untuk teman dan tetangga.",
				Image:       "/static/img/story/story-1.png",
				Alt:         "Awal mula Kedai Rimbun di teras rumah tahun 2018",
			},
			{
				Period:      "2020",
				Title:       "Bermitra dengan Petani Lereng",
				Description: "Menjalin kerja sama langsung dengan petani kopi di Menoreh dan Temanggung untuk menjaga kualitas panen.",
				Image:       "/static/img/story/story-2.png",
				Alt:         "Kerja sama dengan petani kopi lokal di lereng tahun 2020",
			},
			{
				Period:      "2022",
				Title:       "Ruang Seduh yang Lebih Hangat",
				Description: "Membuka ruang duduk kayu di sudut Jalan Melati Kecil agar tamu bisa mengobrol santai tanpa terburu-buru.",
				Image:       "/static/img/story/story-3.png",
				Alt:         "Suasana ruang seduh Kedai Rimbun tahun 2022",
			},
			{
				Period:      "2024",
				Title:       "Rumah Kedua di Sudut Kota",
				Description: "Tetap memegang cara yang sama: memilih biji lokal, menyeduh dengan teliti, dan menyambut siapa pun sebagai kawan.",
				Image:       "/static/img/story/story-4.png",
				Alt:         "Kedai Rimbun saat ini bersama para pelanggan",
			},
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
		Hours:   hours,
		Status:  status,
		Contacts: []ContactLink{
			{Label: "+62 812 3456 7890", Href: template.URL("tel:+6281234567890")},
			{Label: "halo@kedairimbun.id", Href: template.URL("mailto:halo@kedairimbun.id")},
		},
		WhatsApp:  "https://wa.me/6281234567890?text=Halo%20Kedai%20Rimbun",
		MapsURL:   "https://www.google.com/maps/dir/?api=1&destination=" + mapsQuery,
		MapsEmbed: "https://www.google.com/maps?q=" + mapsQuery + "&z=16&output=embed",
		Email:     "mailto:halo@kedairimbun.id",
		Instagram: "https://instagram.com",
		TikTok:    "https://tiktok.com",
		Facebook:  "https://facebook.com",
		Patokan:   "Dekat Tugu Yogyakarta",
		Parkir:    "Tersedia untuk motor dan mobil",
	}
}

// ===== Middleware =====

// securityHeaders menambahkan header keamanan dasar ke semua respons.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

// logRequests mencatat metode, path, dan lama pemrosesan tiap request.
func logRequests() gin.HandlerFunc {
	return func(c *gin.Context) {
		mulai := time.Now()
		c.Next()
		log.Printf("%s %s (%s)", c.Request.Method, c.Request.URL.Path, time.Since(mulai).Round(time.Microsecond))
	}
}

// cacheStatic memberi cache 1 jam untuk file statis (css, js, gambar).
func cacheStatic() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=3600")
		c.Next()
	}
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

	// Mode release secara default agar aman dan tidak mencetak log debug di produksi.
	// Bisa dioverride lewat GIN_MODE (debug/test/release).
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	// Tidak memakai proxy tepercaya karena aplikasi tidak butuh ClientIP;
	// ini mencegah header X-Forwarded-For dipalsukan.
	_ = router.SetTrustedProxies(nil)
	router.Use(gin.Recovery(), logRequests(), securityHeaders())
	router.SetHTMLTemplate(tmpl)

	// File statis di-cache 1 jam lewat middleware khusus kelompok rute ini.
	router.Group("/static", cacheStatic()).StaticFS("/", http.FS(staticFS))

	// Gin mencocokkan "/" secara persis; path lain tetap jatuh ke 404.
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", newPage())
	})

	router.GET("/api/status", func(c *gin.Context) {
		now := time.Now().In(wib)
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, openStatus(now, buildOpeningHours(now)))
	})

	router.GET("/healthz", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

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
