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
	for _, want := range []string{"Menu", "Kopi Susu Aren", "Kirim ke Barista", "Naya", "test-csrf", "KSR-001", `id="pos-menu"`} {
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
