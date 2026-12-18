package handler

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository/memory"
	"landing-page-pkl/internal/service"
)

func newPOSService() *service.POSService {
	return service.NewPOSService(memory.NewStore())
}

func newHandlerTemplates(t *testing.T) *template.Template {
	t.Helper()

	tmpl, err := template.New("root").Funcs(template.FuncMap{
		"seq": func(n int) []int {
			out := make([]int, 0, n)
			for i := 1; i <= n; i++ {
				out = append(out, i)
			}
			return out
		},
	}).ParseFS(os.DirFS("../.."), "web/templates/*/*.html")
	if err != nil {
		t.Fatalf("parse template error = %v", err)
	}
	return tmpl
}

func TestKasirPage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tmpl := newHandlerTemplates(t)
	user := &model.User{ID: 2, Nama: "Naya", Role: model.RoleKasir, Aktif: true}
	h := NewKasirHandler(newPOSService())

	r := gin.New()
	r.SetHTMLTemplate(tmpl)
	r.GET("/kasir", func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, user)
		c.Set(middleware.CSRFContextKey, "test-csrf")
		h.Index(c)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/kasir", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"Menu", "Kopi Susu Aren", "Kirim ke Barista", "Naya", "test-csrf", "KSR-001", `id="pos-menu"`, `data-tipe="dine_in"`, `data-tipe="take_away"`, "Bawa pulang"} {
		if !strings.Contains(body, want) {
			t.Errorf("body tidak memuat %q", want)
		}
	}
}

func TestKasirPageTanpaUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewKasirHandler(newPOSService())
	r := gin.New()
	r.GET("/kasir", h.Index)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/kasir", nil))

	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/login" {
		t.Errorf("Location = %q, want /login", got)
	}
}

func TestKasirPesananDanRiwayatPage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tmpl := newHandlerTemplates(t)
	user := &model.User{ID: 2, Nama: "Naya", Role: model.RoleKasir, Aktif: true}
	h := NewKasirHandler(newPOSService())

	r := gin.New()
	r.SetHTMLTemplate(tmpl)
	withUser := func(handler gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(middleware.ContextUserKey, user)
			c.Set(middleware.CSRFContextKey, "test-csrf")
			handler(c)
		}
	}
	r.GET("/kasir/pesanan", withUser(h.Pesanan))
	r.GET("/kasir/riwayat", withUser(h.Riwayat))

	pesanan := httptest.NewRecorder()
	r.ServeHTTP(pesanan, httptest.NewRequest(http.MethodGet, "/kasir/pesanan", nil))
	if pesanan.Code != http.StatusOK {
		t.Fatalf("GET /kasir/pesanan = %d, want 200", pesanan.Code)
	}
	for _, want := range []string{"Pesanan", "Buka riwayat", `id="pesanan-list"`, `href="/kasir/riwayat"`, "test-csrf", `id="refund-modal"`, `id="refund-modal-alasan"`} {
		if !strings.Contains(pesanan.Body.String(), want) {
			t.Errorf("halaman pesanan tidak memuat %q", want)
		}
	}

	riwayat := httptest.NewRecorder()
	r.ServeHTTP(riwayat, httptest.NewRequest(http.MethodGet, "/kasir/riwayat", nil))
	if riwayat.Code != http.StatusOK {
		t.Fatalf("GET /kasir/riwayat = %d, want 200", riwayat.Code)
	}
	for _, want := range []string{"Riwayat", "Daftar pesanan", `id="riwayat-date"`, `href="/kasir/pesanan"`, "test-csrf", `id="refund-modal"`} {
		if !strings.Contains(riwayat.Body.String(), want) {
			t.Errorf("halaman riwayat tidak memuat %q", want)
		}
	}
}

func TestKasirPesananAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tmpl := newHandlerTemplates(t)
	user := &model.User{ID: 1, Nama: "Admin Kedai", Role: model.RoleAdmin, Aktif: true}
	h := NewKasirHandler(newPOSService())

	r := gin.New()
	r.SetHTMLTemplate(tmpl)
	r.GET("/kasir/pesanan", func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, user)
		c.Set(middleware.CSRFContextKey, "test-csrf")
		h.Pesanan(c)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/kasir/pesanan", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /kasir/pesanan admin = %d, want 200", w.Code)
	}
	for _, want := range []string{"Ruang Kerja Admin", "Dashboard", `href="/admin"`, "Admin Kedai"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("halaman admin tidak memuat %q", want)
		}
	}
}
