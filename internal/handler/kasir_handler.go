package handler

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
)

// KasirHandler melayani layar kasir.
type KasirHandler struct {
	pos POSProvider
}

// NewKasirHandler membuat handler layar kasir dengan layanan POS.
func NewKasirHandler(pos POSProvider) *KasirHandler {
	return &KasirHandler{pos: pos}
}

// kasirMenu adalah satu menu pada grid kasir.
type kasirMenu struct {
	ID         int64
	Nama       string
	Deskripsi  string
	Harga      int64
	HargaLabel string
	Station    string
	Kategori   string
	Gambar     string
}

type kasirPageData struct {
	Title      string
	User       *model.User
	CSRF       string
	Greeting   string
	Tanggal    string
	TanggalISO string
	Active     string
	NomorLabel string
	Categories []string
	Menu       []kasirMenu
	MenuJSON   template.JS
}

// Index merender layar kasir untuk staf yang sudah login.
func (h *KasirHandler) Index(c *gin.Context) {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	now := time.Now().In(wib)

	menu := model.MenuData{}
	nomorLabel := "KSR-001"
	if h.pos != nil {
		menu, _ = h.pos.Menu(c.Request.Context())
		nomorLabel = h.pos.NextLabel(c.Request.Context(), now)
	}

	menuJSON, err := json.Marshal(buildMenuResponse(menu))
	if err != nil {
		menuJSON = []byte("{}")
	}

	c.HTML(http.StatusOK, "pos", kasirPageData{
		Title:      "Kasir — Kedai Rimbun",
		User:       user,
		CSRF:       middleware.CSRFFor(c),
		Greeting:   greeting(now),
		Tanggal:    formatTanggal(now),
		TanggalISO: now.Format("2006-01-02"),
		Active:     "menu",
		NomorLabel: nomorLabel,
		Categories: kategoriList(menu),
		Menu:       buildKasirMenu(menu),
		MenuJSON:   template.JS(menuJSON),
	})
}

// Pesanan merender daftar pesanan aktif untuk kasir dan admin.
func (h *KasirHandler) Pesanan(c *gin.Context) {
	h.renderDaftar(c, "pos_pesanan", "Pesanan — Kedai Rimbun", "pesanan")
}

// Riwayat merender riwayat pesanan satu tanggal untuk kasir dan admin.
func (h *KasirHandler) Riwayat(c *gin.Context) {
	h.renderDaftar(c, "pos_riwayat", "Riwayat — Kedai Rimbun", "riwayat")
}

func (h *KasirHandler) renderDaftar(c *gin.Context, templateName, title, active string) {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	now := time.Now().In(wib)
	c.Header("Cache-Control", "no-store")
	c.HTML(http.StatusOK, templateName, kasirPageData{
		Title:      title,
		User:       user,
		CSRF:       middleware.CSRFFor(c),
		Greeting:   greeting(now),
		Tanggal:    formatTanggal(now),
		TanggalISO: now.Format("2006-01-02"),
		Active:     active,
	})
}

func kategoriList(menu model.MenuData) []string {
	out := make([]string, 0, len(menu.Categories)+1)
	out = append(out, "Semua")
	for _, category := range menu.Categories {
		out = append(out, category.Nama)
	}
	return out
}

func buildKasirMenu(menu model.MenuData) []kasirMenu {
	kategori := make(map[int64]string, len(menu.Categories))
	for _, category := range menu.Categories {
		kategori[category.ID] = category.Nama
	}

	out := make([]kasirMenu, 0, len(menu.Items))
	for _, detail := range menu.Items {
		if !detail.Item.Tersedia || !detail.Item.Aktif {
			continue
		}
		out = append(out, kasirMenu{
			ID:         detail.Item.ID,
			Nama:       detail.Item.Nama,
			Deskripsi:  detail.Item.Deskripsi,
			Harga:      detail.Item.Harga,
			HargaLabel: rupiah(detail.Item.Harga),
			Station:    detail.Item.Station,
			Kategori:   kategori[detail.Item.CategoryID],
			Gambar:     detail.Item.GambarSrc(),
		})
	}
	return out
}

func greeting(now time.Time) string {
	switch h := now.Hour(); {
	case h < 11:
		return "Selamat pagi"
	case h < 15:
		return "Selamat siang"
	case h < 18:
		return "Selamat sore"
	default:
		return "Selamat malam"
	}
}

var bulanSingkat = [...]string{
	"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

func formatTanggal(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), bulanSingkat[int(t.Month())], t.Year())
}

func rupiah(n int64) string {
	s := fmt.Sprintf("%d", n)
	out := make([]byte, 0, len(s)+len(s)/3)
	start := len(s) % 3
	if start > 0 {
		out = append(out, s[:start]...)
	}
	for i := start; i < len(s); i += 3 {
		if len(out) > 0 {
			out = append(out, '.')
		}
		out = append(out, s[i:i+3]...)
	}
	return "Rp" + string(out)
}
