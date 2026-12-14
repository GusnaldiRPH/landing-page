package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCSRFGetMenyiapkanToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var token string
	r := gin.New()
	r.Use(CSRF(false))
	r.GET("/form", func(c *gin.Context) {
		token = CSRFFor(c)
		c.String(http.StatusOK, "ok")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/form", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if token == "" {
		t.Fatal("token CSRF kosong")
	}

	cookies := w.Result().Cookies()
	var csrfCookie *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == CSRFCookieName {
			csrfCookie = cookie
			break
		}
	}
	if csrfCookie == nil {
		t.Fatal("cookie CSRF tidak ditemukan")
	}
	if csrfCookie.Value != token {
		t.Errorf("cookie CSRF = %q, token context = %q", csrfCookie.Value, token)
	}
	if !csrfCookie.HttpOnly {
		t.Error("cookie CSRF harus HttpOnly")
	}
	if csrfCookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", csrfCookie.SameSite)
	}
}

func TestCSRFGetMemakaiTokenYangSudahAda(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var token string
	r := gin.New()
	r.Use(CSRF(false))
	r.GET("/form", func(c *gin.Context) {
		token = CSRFFor(c)
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/form", nil)
	req.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "token-lama"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if token != "token-lama" {
		t.Fatalf("token context = %q, want token-lama", token)
	}
}

func TestCSRFPost(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		cookie     string
		formToken  string
		wantStatus int
	}{
		{
			name:       "valid",
			cookie:     "token-sama",
			formToken:  "token-sama",
			wantStatus: http.StatusOK,
		},
		{
			name:       "tanpa cookie",
			formToken:  "token-sama",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "token berbeda",
			cookie:     "token-sama",
			formToken:  "token-lain",
			wantStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(CSRF(false))
			r.POST("/submit", func(c *gin.Context) {
				c.String(http.StatusOK, "ok")
			})

			body := strings.NewReader("csrf_token=" + tt.formToken)
			req := httptest.NewRequest(http.MethodPost, "/submit", body)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: tt.cookie})
			}

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestCSRFPostHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(CSRF(false))
	r.POST("/api/submit", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/submit", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", "token-sama")
	req.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "token-sama"})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
}

func TestClearCSRFCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/logout", func(c *gin.Context) {
		ClearCSRFCookie(c, false)
		c.Status(http.StatusNoContent)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/logout", nil))

	cookies := w.Result().Cookies()
	var csrfCookie *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == CSRFCookieName {
			csrfCookie = cookie
			break
		}
	}
	if csrfCookie == nil {
		t.Fatal("cookie CSRF tidak ditemukan")
	}
	if csrfCookie.MaxAge >= 0 {
		t.Errorf("MaxAge = %d, want negatif", csrfCookie.MaxAge)
	}
}
