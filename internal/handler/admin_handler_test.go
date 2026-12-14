package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
)

func TestAdminPage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tmpl := newHandlerTemplates(t)
	user := &model.User{ID: 1, Nama: "Admin Kedai", Role: model.RoleAdmin, Aktif: true}
	h := NewAdminHandler(newPOSService())

	r := gin.New()
	r.SetHTMLTemplate(tmpl)
	r.GET("/admin", func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, user)
		c.Set(middleware.CSRFContextKey, "test-csrf")
		h.Index(c)
	})
	r.GET("/api/admin/summary", func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, user)
		h.Summary(c)
	})

	page := httptest.NewRecorder()
	r.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if page.Code != http.StatusOK {
		t.Fatalf("GET /admin = %d, want 200", page.Code)
	}
	for _, want := range []string{"Ringkasan", "Admin Kedai", "adm-total", "test-csrf"} {
		if !strings.Contains(page.Body.String(), want) {
			t.Errorf("body tidak memuat %q", want)
		}
	}

	api := httptest.NewRecorder()
	r.ServeHTTP(api, httptest.NewRequest(http.MethodGet, "/api/admin/summary", nil))
	if api.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/summary = %d, want 200", api.Code)
	}
	if !strings.Contains(api.Body.String(), "total_penjualan") {
		t.Errorf("body = %s, want memuat total_penjualan", api.Body.String())
	}
}

func TestAdminPageTanpaUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewAdminHandler(newPOSService())
	r := gin.New()
	r.GET("/admin", h.Index)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/login" {
		t.Errorf("Location = %q, want /login", got)
	}
}