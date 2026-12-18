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

func TestKDSPage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tmpl := newHandlerTemplates(t)
	user := &model.User{ID: 3, Nama: "Bagas", Role: model.RoleBarista, Aktif: true}
	h := NewKDSHandler(newPOSService())

	r := gin.New()
	r.SetHTMLTemplate(tmpl)
	r.GET("/kds/bar", func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, user)
		c.Set(middleware.CSRFContextKey, "test-csrf")
	}, h.Index(model.StationBar))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/kds/bar", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"Antrean", "Layar Barista", "Bagas", `data-station="bar"`, "test-csrf", `id="refund-modal"`} {
		if !strings.Contains(body, want) {
			t.Errorf("body tidak memuat %q", want)
		}
	}
}

func TestKDSPageDapur(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tmpl := newHandlerTemplates(t)
	user := &model.User{ID: 4, Nama: "Sari", Role: model.RoleKoki, Aktif: true}
	h := NewKDSHandler(newPOSService())

	r := gin.New()
	r.SetHTMLTemplate(tmpl)
	r.GET("/kds/dapur", func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, user)
		c.Set(middleware.CSRFContextKey, "test-csrf")
	}, h.Index(model.StationDapur))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/kds/dapur", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), `data-station="dapur"`) {
		t.Error("body tidak memuat data-station dapur")
	}
}
