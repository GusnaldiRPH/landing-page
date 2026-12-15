package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// PublicHandler melayani halaman landing dan endpoint status buka/tutup kedai.
type PublicHandler struct{}

// NewPublicHandler membuat handler untuk halaman publik.
func NewPublicHandler() *PublicHandler {
	return &PublicHandler{}
}

// Index merender halaman utama Kedai Rimbun.
func (h *PublicHandler) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "base", newPage())
}

// Status mengembalikan status buka/tutup kedai dalam format JSON.
func (h *PublicHandler) Status(c *gin.Context) {
	now := time.Now().In(wib)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, openStatus(now, buildOpeningHours(now)))
}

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
			{"01", "Kopi Susu Aren", "Espresso, susu segar, dan gula aren yang manis legit. Bisa pilih tingkat gula dan jenis susu.", "18K", "Paling Laris", "/static/img/MenuItem/kopi-susu-aren.png"},
			{"02", "Americano", "Espresso bersih dengan air mineral, ringan dan menyegarkan untuk teman bekerja.", "22K", "Pilihan Barista", "/static/img/MenuItem/americano.png"},
			{"03", "Pandan Latte", "Espresso dan susu dengan aroma pandan yang harum, lembut dan wangi.", "25K", "Khas Kedai", "/static/img/MenuItem/pandan-latte.png"},
			{"04", "Kopi Kelapa", "Espresso berpadu kelapa muda, segar dengan sentuhan manis alami.", "29K", "Segar", "/static/img/MenuItem/kopi-kelapa.png"},
			{"05", "Matcha Susu", "Matcha dengan susu segar, pahit lembut yang seimbang dan creamy.", "32K", "Non-Kopi", "/static/img/MenuItem/matcha-susu.png"},
			{"06", "Cokelat Dingin", "Cokelat pekat dengan susu segar, disajikan dingin dan menyegarkan.", "29K", "Favorit Dingin", "/static/img/MenuItem/cokelat-dingin.png"},
			{"07", "Roti Bakar Srikaya", "Roti bakar hangat dengan selai srikaya dan mentega, renyah di luar, lembut di dalam.", "30K", "Teman Ngopi", "/static/img/MenuItem/roti-bakar-srikaya.png"},
			{"08", "Pisang Kayu Manis", "Pisang matang dengan taburan kayu manis, hangat dan wangi.", "20K", "Camilan", "/static/img/MenuItem/pisang-kayu-manis.png"},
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
