package handler

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/service"
)

type fakeAuthProvider struct {
	user     *model.User
	token    string
	loginErr error
	authUser *model.User
	authErr  error
	lastPin  string
}

func (f *fakeAuthProvider) LoginByPIN(_ context.Context, pin string) (*model.User, string, error) {
	f.lastPin = pin
	return f.user, f.token, f.loginErr
}

func (f *fakeAuthProvider) Authenticate(_ context.Context, _ string) (*model.User, error) {
	return f.authUser, f.authErr
}

func newAuthTestRouter(t *testing.T, provider AuthProvider, user *model.User) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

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

	h := NewAuthHandler(provider, false)
	r := gin.New()
	r.SetHTMLTemplate(tmpl)

	r.GET("/login", func(c *gin.Context) {
		c.Set(middleware.CSRFContextKey, "test-csrf")
		h.LoginPage(c)
	})
	r.POST("/login", func(c *gin.Context) {
		c.Set(middleware.CSRFContextKey, "test-csrf")
		h.Login(c)
	})
	r.POST("/logout", h.Logout)
	r.GET("/staff", func(c *gin.Context) {
		if user != nil {
			c.Set(middleware.ContextUserKey, user)
		}
		c.Set(middleware.CSRFContextKey, "test-csrf")
		h.Staff(c)
	})

	return r
}

func TestLoginPage(t *testing.T) {
	r := newAuthTestRouter(t, &fakeAuthProvider{}, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/login", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"Masuk", "kerja", "test-csrf", `name="pin"`} {
		if !strings.Contains(body, want) {
			t.Errorf("body tidak memuat %q", want)
		}
	}
}

func TestLoginPageSudahLogin(t *testing.T) {
	user := &model.User{ID: 1, Nama: "Naya", Role: model.RoleKasir, Aktif: true}
	r := newAuthTestRouter(t, &fakeAuthProvider{authUser: user}, nil)

	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/kasir" {
		t.Errorf("Location = %q, want /kasir", got)
	}
}

func TestLoginSukses(t *testing.T) {
	user := &model.User{ID: 2, Nama: "Naya", Role: model.RoleKasir, Aktif: true}
	provider := &fakeAuthProvider{user: user, token: "session-token"}
	r := newAuthTestRouter(t, provider, nil)

	form := url.Values{
		"pin": {"222222"},
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/kasir" {
		t.Errorf("Location = %q, want /kasir", got)
	}
	if provider.lastPin != "222222" {
		t.Errorf("pin login = %q, want 222222", provider.lastPin)
	}

	sessionCookie := findCookie(w.Result().Cookies(), middleware.SessionCookieName)
	if sessionCookie == nil {
		t.Fatal("cookie sesi tidak ditemukan")
	}
	if sessionCookie.Value != "session-token" {
		t.Errorf("cookie sesi = %q, want session-token", sessionCookie.Value)
	}
	if !sessionCookie.HttpOnly {
		t.Error("cookie sesi harus HttpOnly")
	}
	if sessionCookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", sessionCookie.SameSite)
	}
	if sessionCookie.MaxAge != int(service.SessionTTL.Seconds()) {
		t.Errorf("MaxAge = %d, want %d", sessionCookie.MaxAge, int(service.SessionTTL.Seconds()))
	}

	csrfCookie := findCookie(w.Result().Cookies(), middleware.CSRFCookieName)
	if csrfCookie == nil || csrfCookie.MaxAge >= 0 {
		t.Errorf("cookie CSRF harus dihapus, got %+v", csrfCookie)
	}
}

func TestLoginAdminKeStaff(t *testing.T) {
	user := &model.User{ID: 1, Nama: "Admin", Role: model.RoleAdmin, Aktif: true}
	r := newAuthTestRouter(t, &fakeAuthProvider{user: user, token: "session-token"}, nil)

	form := url.Values{"pin": {"111111"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/staff" {
		t.Errorf("Location = %q, want /staff", got)
	}
}

func TestLoginSuksesNext(t *testing.T) {
	user := &model.User{ID: 2, Nama: "Naya", Role: model.RoleKasir, Aktif: true}
	r := newAuthTestRouter(t, &fakeAuthProvider{user: user, token: "session-token"}, nil)

	form := url.Values{"pin": {"222222"}, "next": {"/kasir?x=1"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/kasir?x=1" {
		t.Errorf("Location = %q, want /kasir?x=1", got)
	}
}

func TestLoginGagal(t *testing.T) {
	r := newAuthTestRouter(t, &fakeAuthProvider{loginErr: service.ErrInvalidCredentials}, nil)

	form := url.Values{"pin": {"000000"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if !strings.Contains(w.Body.String(), "PIN salah") {
		t.Error("body tidak memuat pesan PIN salah")
	}
}

func TestLoginDatabaseUnavailable(t *testing.T) {
	r := newAuthTestRouter(t, &fakeAuthProvider{loginErr: service.ErrAuthUnavailable}, nil)

	form := url.Values{"pin": {"222222"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Layanan login belum tersedia") {
		t.Error("body tidak memuat pesan layanan login")
	}
}

func TestLoginNextTidakAman(t *testing.T) {
	user := &model.User{ID: 2, Nama: "Naya", Role: model.RoleKasir, Aktif: true}
	r := newAuthTestRouter(t, &fakeAuthProvider{user: user, token: "session-token"}, nil)

	form := url.Values{"pin": {"222222"}, "next": {"//evil.example"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/kasir" {
		t.Errorf("Location = %q, want /kasir", got)
	}
}

func TestStaff(t *testing.T) {
	user := &model.User{ID: 1, Nama: "Admin Kedai", Role: model.RoleAdmin, Aktif: true}
	r := newAuthTestRouter(t, &fakeAuthProvider{}, user)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/staff", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"Halo, Admin Kedai.", "admin", "Keluar", "test-csrf"} {
		if !strings.Contains(body, want) {
			t.Errorf("body tidak memuat %q", want)
		}
	}
}

func TestStaffTanpaUser(t *testing.T) {
	r := newAuthTestRouter(t, &fakeAuthProvider{}, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/staff", nil))

	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/login" {
		t.Errorf("Location = %q, want /login", got)
	}
}

func TestLogout(t *testing.T) {
	r := newAuthTestRouter(t, &fakeAuthProvider{}, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/logout", nil))

	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/login" {
		t.Errorf("Location = %q, want /login", got)
	}

	sessionCookie := findCookie(w.Result().Cookies(), middleware.SessionCookieName)
	if sessionCookie == nil || sessionCookie.MaxAge >= 0 {
		t.Errorf("cookie sesi harus dihapus, got %+v", sessionCookie)
	}
	csrfCookie := findCookie(w.Result().Cookies(), middleware.CSRFCookieName)
	if csrfCookie == nil || csrfCookie.MaxAge >= 0 {
		t.Errorf("cookie CSRF harus dihapus, got %+v", csrfCookie)
	}
}

func TestSafeNext(t *testing.T) {
	tests := []struct {
		next string
		want string
	}{
		{next: "", want: ""},
		{next: "/staff", want: "/staff"},
		{next: "/staff?x=1", want: "/staff?x=1"},
		{next: "staff", want: ""},
		{next: "https://evil.example", want: ""},
		{next: "//evil.example", want: ""},
		{next: `/\evil.example`, want: ""},
		{next: "/login", want: ""},
		{next: "/logout", want: ""},
		{next: "javascript:alert(1)", want: ""},
		{next: "/%2f%2fevil.example", want: ""},
	}

	for _, tt := range tests {
		if got := safeNext(tt.next); got != tt.want {
			t.Errorf("safeNext(%q) = %q, want %q", tt.next, got, tt.want)
		}
	}
}

func TestHomeForRole(t *testing.T) {
	tests := []struct {
		role string
		want string
	}{
		{role: model.RoleKasir, want: "/kasir"},
		{role: model.RoleBarista, want: "/kds/bar"},
		{role: model.RoleKoki, want: "/kds/dapur"},
		{role: model.RoleAdmin, want: "/staff"},
	}
	for _, tt := range tests {
		if got := homeForRole(tt.role); got != tt.want {
			t.Errorf("homeForRole(%q) = %q, want %q", tt.role, got, tt.want)
		}
	}
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}
