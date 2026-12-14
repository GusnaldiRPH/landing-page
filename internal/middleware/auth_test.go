package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/model"
)

type fakeAuthenticator struct {
	user *model.User
	err  error
}

func (f fakeAuthenticator) Authenticate(_ context.Context, _ string) (*model.User, error) {
	return f.user, f.err
}

func TestAuthTanpaCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/staff", Auth(fakeAuthenticator{}), func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/staff", nil))

	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", w.Code)
	}
	if got := w.Header().Get("Location"); got != "/login?next=%2Fstaff" {
		t.Errorf("Location = %q, want %q", got, "/login?next=%2Fstaff")
	}
}

func TestAuthDenganSesiValid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	user := &model.User{ID: 7, Nama: "Admin", Role: model.RoleAdmin, Aktif: true}

	var got *model.User
	r := gin.New()
	r.GET("/staff", Auth(fakeAuthenticator{user: user}), func(c *gin.Context) {
		got, _ = UserFromContext(c)
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/staff", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "token"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got == nil || got.ID != user.ID {
		t.Fatalf("user context = %+v, want ID %d", got, user.ID)
	}
}

func TestAuthSesiTidakValid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/staff", Auth(fakeAuthenticator{err: errors.New("invalid")}), func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/staff", nil)
	req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "rusak"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", w.Code)
	}
}

func TestAuthApiMengembalikan401(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/api/private", Auth(fakeAuthenticator{}), func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/private", nil))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if !strings.Contains(w.Body.String(), "unauthorized") {
		t.Errorf("body = %q, want memuat unauthorized", w.Body.String())
	}
}

func TestRequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		path       string
		user       *model.User
		accept     string
		wantStatus int
	}{
		{
			name:       "peran diizinkan",
			path:       "/admin",
			user:       &model.User{ID: 1, Role: model.RoleAdmin},
			wantStatus: http.StatusOK,
		},
		{
			name:       "peran ditolak",
			path:       "/admin",
			user:       &model.User{ID: 1, Role: model.RoleKasir},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "api peran ditolak",
			path:       "/api/admin",
			user:       &model.User{ID: 1, Role: model.RoleKasir},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "tanpa user redirect",
			path:       "/admin",
			wantStatus: http.StatusFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			handlers := []gin.HandlerFunc{}
			if tt.user != nil {
				handlers = append(handlers, Auth(fakeAuthenticator{user: tt.user}))
			}
			handlers = append(handlers, RequireRole(model.RoleAdmin), func(c *gin.Context) {
				c.String(http.StatusOK, "ok")
			})
			r.GET(tt.path, handlers...)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.user != nil {
				req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "token"})
			}
			if tt.accept != "" {
				req.Header.Set("Accept", tt.accept)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestUserFromContextKosong(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if _, ok := UserFromContext(c); ok {
		t.Fatal("UserFromContext() = true, want false")
	}
}
