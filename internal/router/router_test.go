package router

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/config"
)

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()

	content := os.DirFS("../..")
	staticFS, err := fs.Sub(content, "web/static")
	if err != nil {
		t.Fatalf("gagal membuka folder static: %v", err)
	}

	cfg := config.Config{
		SessionSecret: "0123456789abcdef0123456789abcdef",
	}

	r, err := New(content, staticFS, nil, cfg)
	if err != nil {
		t.Fatalf("gagal merakit router: %v", err)
	}
	return r
}

func TestRuteLandingDanStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := newTestRouter(t)

	index := httptest.NewRecorder()
	r.ServeHTTP(index, httptest.NewRequest(http.MethodGet, "/", nil))
	if index.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", index.Code)
	}
	for _, teks := range []string{"Kedai Rimbun", "Kopi Susu Kampung", "Mampir, Yuk"} {
		if !strings.Contains(index.Body.String(), teks) {
			t.Errorf("halaman utama tidak memuat %q", teks)
		}
	}

	health := httptest.NewRecorder()
	r.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK || health.Body.String() != "ok" {
		t.Fatalf("GET /healthz = %d %q, want 200 %q", health.Code, health.Body.String(), "ok")
	}

	status := httptest.NewRecorder()
	r.ServeHTTP(status, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if status.Code != http.StatusOK {
		t.Fatalf("GET /api/status = %d, want 200", status.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(status.Body.Bytes(), &payload); err != nil {
		t.Fatalf("respons /api/status bukan JSON valid: %v", err)
	}
	if _, ok := payload["is_open"]; !ok {
		t.Errorf("respons /api/status tidak memuat is_open: %v", payload)
	}

	statis := httptest.NewRecorder()
	r.ServeHTTP(statis, httptest.NewRequest(http.MethodGet, "/static/css/style.css", nil))
	if statis.Code != http.StatusOK {
		t.Fatalf("GET /static/css/style.css = %d, want 200", statis.Code)
	}
}

func TestRuteAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := newTestRouter(t)

	login := httptest.NewRecorder()
	r.ServeHTTP(login, httptest.NewRequest(http.MethodGet, "/login", nil))
	if login.Code != http.StatusOK {
		t.Fatalf("GET /login = %d, want 200", login.Code)
	}
	if !strings.Contains(login.Body.String(), "Masuk Staf") {
		t.Error("halaman login tidak memuat judul Masuk Staf")
	}

	staff := httptest.NewRecorder()
	r.ServeHTTP(staff, httptest.NewRequest(http.MethodGet, "/staff", nil))
	if staff.Code != http.StatusFound {
		t.Fatalf("GET /staff tanpa sesi = %d, want 302", staff.Code)
	}
	if got := staff.Header().Get("Location"); got != "/login?next=%2Fstaff" {
		t.Errorf("redirect /staff = %q, want %q", got, "/login?next=%2Fstaff")
	}

	post := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("username=admin&password=rahasia"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.ServeHTTP(post, req)
	if post.Code != http.StatusForbidden {
		t.Fatalf("POST /login tanpa CSRF = %d, want 403", post.Code)
	}
}
