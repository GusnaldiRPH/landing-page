package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository"
	"landing-page-pkl/internal/repository/memory"
	"landing-page-pkl/internal/service"
)

func newAdminService() *service.AdminService {
	return service.NewAdminService(memory.NewStore(), repository.NewDemoUserRepository())
}

func newAdminRouter(t *testing.T) (*gin.Engine, *service.AdminService) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	svc := newAdminService()
	h := NewAdminHandler(svc)
	user := &model.User{ID: 1, Nama: "Admin Kedai", Role: model.RoleAdmin, Aktif: true}

	withUser := func(handler gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(middleware.ContextUserKey, user)
			c.Set(middleware.CSRFContextKey, "test-csrf")
			handler(c)
		}
	}

	r := gin.New()
	r.SetHTMLTemplate(newHandlerTemplates(t))
	r.GET("/admin", withUser(h.Dashboard))
	r.GET("/admin/menu", withUser(h.MenuPage))
	r.GET("/admin/staf", withUser(h.StaffPage))
	r.GET("/admin/laporan", withUser(h.ReportPage))
	r.GET("/api/admin/summary", withUser(h.Summary))
	r.GET("/api/admin/menu", withUser(h.AdminMenu))
	r.POST("/api/admin/menu", withUser(h.CreateMenu))
	r.PATCH("/api/admin/menu/:id", withUser(h.UpdateMenu))
	r.POST("/api/admin/menu/:id/status", withUser(h.SetMenuStatus))
	r.GET("/api/admin/categories", withUser(h.Categories))
	r.POST("/api/admin/categories", withUser(h.CreateCategory))
	r.PATCH("/api/admin/categories/:id", withUser(h.UpdateCategory))
	r.DELETE("/api/admin/categories/:id", withUser(h.DeleteCategory))
	r.GET("/api/admin/users", withUser(h.Users))
	r.POST("/api/admin/users", withUser(h.CreateUser))
	r.PATCH("/api/admin/users/:id", withUser(h.UpdateUser))
	r.POST("/api/admin/users/:id/pin", withUser(h.ResetPIN))
	r.GET("/api/admin/reports", withUser(h.Report))
	r.GET("/api/admin/reports/export.csv", withUser(h.ExportReport))
	return r, svc
}

func TestAdminPages(t *testing.T) {
	r, _ := newAdminRouter(t)

	cases := []struct {
		path string
		want []string
	}{
		{"/admin", []string{"Ringkasan", "Admin Kedai", "adm-total", "test-csrf", `href="/admin/menu"`}},
		{"/admin/menu", []string{"Kelola", "Daftar menu", "adm-menu-rows", "adm-menu-modal", "test-csrf"}},
		{"/admin/staf", []string{"Kelola", "Daftar staf", "adm-staf-rows", "adm-pin-modal", "test-csrf"}},
		{"/admin/laporan", []string{"Laporan", "Penjualan per hari", "adm-report-days", "adm-report-export", "test-csrf"}},
	}

	for _, tc := range cases {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", tc.path, w.Code)
		}
		for _, want := range tc.want {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("GET %s tidak memuat %q", tc.path, want)
			}
		}
	}
}

func TestAdminPageTanpaUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewAdminHandler(newAdminService())
	r := gin.New()
	r.GET("/admin", h.Dashboard)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/login" {
		t.Errorf("Location = %q, want /login", got)
	}
}

func TestAdminSummary(t *testing.T) {
	r, _ := newAdminRouter(t)

	w := doJSON(t, r, http.MethodGet, "/api/admin/summary", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/summary = %d, want 200: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "total_penjualan") {
		t.Errorf("body = %s, want memuat total_penjualan", w.Body.String())
	}

	bad := doJSON(t, r, http.MethodGet, "/api/admin/summary?date=2026-02-31", "")
	if bad.Code != http.StatusBadRequest {
		t.Errorf("tanggal tidak valid = %d, want 400", bad.Code)
	}
}

func TestAdminMenuCRUD(t *testing.T) {
	r, _ := newAdminRouter(t)

	cat := doJSON(t, r, http.MethodPost, "/api/admin/categories", `{"nama":"Minuman Baru","urutan":9}`)
	if cat.Code != http.StatusCreated {
		t.Fatalf("buat kategori = %d, want 201: %s", cat.Code, cat.Body.String())
	}
	var category model.Category
	if err := json.Unmarshal(cat.Body.Bytes(), &category); err != nil {
		t.Fatalf("respons kategori: %v", err)
	}
	if category.ID == 0 || !strings.Contains(cat.Body.String(), `"nama"`) || strings.Contains(cat.Body.String(), `"Nama"`) {
		t.Fatalf("respons kategori tidak konsisten: %s", cat.Body.String())
	}

	body := `{"nama":"Es Kopi Baru","kategori_id":` + jsonNumber(category.ID) + `,"deskripsi":"Enak","harga":21000,"station":"bar","gambar":"/static/img/MenuItem/americano.png","tersedia":true,"aktif":true}`
	item := doJSON(t, r, http.MethodPost, "/api/admin/menu", body)
	if item.Code != http.StatusCreated {
		t.Fatalf("buat menu = %d, want 201: %s", item.Code, item.Body.String())
	}
	var menuItem model.MenuItem
	if err := json.Unmarshal(item.Body.Bytes(), &menuItem); err != nil {
		t.Fatalf("respons menu: %v", err)
	}

	update := doJSON(t, r, http.MethodPatch, "/api/admin/menu/"+jsonNumber(menuItem.ID), `{"nama":"Es Kopi Spesial","kategori_id":`+jsonNumber(category.ID)+`,"harga":24000,"station":"bar","tersedia":false,"aktif":true}`)
	if update.Code != http.StatusOK {
		t.Fatalf("ubah menu = %d, want 200: %s", update.Code, update.Body.String())
	}

	status := doJSON(t, r, http.MethodPost, "/api/admin/menu/"+jsonNumber(menuItem.ID)+"/status", `{"tersedia":true}`)
	if status.Code != http.StatusOK {
		t.Fatalf("ubah status = %d, want 200: %s", status.Code, status.Body.String())
	}

	list := doJSON(t, r, http.MethodGet, "/api/admin/menu", "")
	if list.Code != http.StatusOK {
		t.Fatalf("daftar menu = %d, want 200: %s", list.Code, list.Body.String())
	}
	if !strings.Contains(list.Body.String(), "Es Kopi Spesial") {
		t.Errorf("daftar menu tidak memuat menu baru")
	}

	used := doJSON(t, r, http.MethodDelete, "/api/admin/categories/"+jsonNumber(category.ID), "")
	if used.Code != http.StatusConflict {
		t.Errorf("hapus kategori terpakai = %d, want 409: %s", used.Code, used.Body.String())
	}
}

func TestAdminStaff(t *testing.T) {
	r, _ := newAdminRouter(t)

	created := doJSON(t, r, http.MethodPost, "/api/admin/users", `{"nama":"Baru","username":"baru","role":"kasir","pin":"123456","aktif":true}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("buat staf = %d, want 201: %s", created.Code, created.Body.String())
	}
	var user struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &user); err != nil {
		t.Fatalf("respons staf: %v", err)
	}

	duplicate := doJSON(t, r, http.MethodPost, "/api/admin/users", `{"nama":"Baru Lagi","username":"baru","role":"kasir","pin":"123456"}`)
	if duplicate.Code != http.StatusConflict {
		t.Errorf("username duplikat = %d, want 409: %s", duplicate.Code, duplicate.Body.String())
	}

	update := doJSON(t, r, http.MethodPatch, "/api/admin/users/"+jsonNumber(user.ID), `{"nama":"Baru Diubah","username":"baru","role":"barista","aktif":true}`)
	if update.Code != http.StatusOK {
		t.Fatalf("ubah staf = %d, want 200: %s", update.Code, update.Body.String())
	}

	pin := doJSON(t, r, http.MethodPost, "/api/admin/users/"+jsonNumber(user.ID)+"/pin", `{"pin":"654321"}`)
	if pin.Code != http.StatusOK {
		t.Fatalf("reset PIN = %d, want 200: %s", pin.Code, pin.Body.String())
	}

	badPin := doJSON(t, r, http.MethodPost, "/api/admin/users/"+jsonNumber(user.ID)+"/pin", `{"pin":"12"}`)
	if badPin.Code != http.StatusBadRequest {
		t.Errorf("PIN tidak valid = %d, want 400", badPin.Code)
	}
}

func TestAdminReport(t *testing.T) {
	r, _ := newAdminRouter(t)

	w := doJSON(t, r, http.MethodGet, "/api/admin/reports", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET laporan = %d, want 200: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "per_hari") {
		t.Errorf("body = %s, want memuat per_hari", w.Body.String())
	}

	bad := doJSON(t, r, http.MethodGet, "/api/admin/reports?from=2026-02-10&to=2026-02-01", "")
	if bad.Code != http.StatusBadRequest {
		t.Errorf("rentang terbalik = %d, want 400", bad.Code)
	}

	export := doJSON(t, r, http.MethodGet, "/api/admin/reports/export.csv", "")
	if export.Code != http.StatusOK {
		t.Fatalf("export CSV = %d, want 200", export.Code)
	}
	if !strings.Contains(export.Header().Get("Content-Type"), "text/csv") {
		t.Errorf("Content-Type = %q, want text/csv", export.Header().Get("Content-Type"))
	}
}

func jsonNumber(id int64) string {
	return strconv.FormatInt(id, 10)
}
