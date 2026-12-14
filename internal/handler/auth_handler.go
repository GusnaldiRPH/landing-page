package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/service"
)

// AuthProvider adalah bagian AuthService yang dibutuhkan handler.
type AuthProvider interface {
	LoginByPIN(ctx context.Context, pin string) (*model.User, string, error)
	Authenticate(ctx context.Context, token string) (*model.User, error)
}

// AuthHandler melayani login PIN, logout, dan dashboard staf sementara.
type AuthHandler struct {
	auth     AuthProvider
	isVercel bool
}

// NewAuthHandler membuat handler autentikasi.
func NewAuthHandler(auth AuthProvider, isVercel bool) *AuthHandler {
	return &AuthHandler{auth: auth, isVercel: isVercel}
}

type loginPageData struct {
	Title string
	Error string
	Next  string
	CSRF  string
}

type staffPageData struct {
	Title string
	User  *model.User
	CSRF  string
}

// LoginPage menampilkan keypad PIN. Staf yang sudah punya sesi valid langsung
// diarahkan ke halaman sesuai perannya.
func (h *AuthHandler) LoginPage(c *gin.Context) {
	if token, err := c.Cookie(middleware.SessionCookieName); err == nil && token != "" {
		if user, err := h.auth.Authenticate(c.Request.Context(), token); err == nil {
			c.Redirect(http.StatusFound, homeForRole(user.Role))
			return
		}
	}

	c.HTML(http.StatusOK, "login", loginPageData{
		Title: "Masuk Kerja — Kedai Rimbun",
		Next:  safeNext(c.Query("next")),
		CSRF:  middleware.CSRFFor(c),
	})
}

// Login memproses PIN dan memasang cookie sesi.
func (h *AuthHandler) Login(c *gin.Context) {
	pin := strings.TrimSpace(c.PostForm("pin"))
	next := safeNext(c.PostForm("next"))

	user, token, err := h.auth.LoginByPIN(c.Request.Context(), pin)
	if err != nil {
		status := http.StatusUnauthorized
		message := "PIN salah, coba lagi."

		switch {
		case errors.Is(err, service.ErrAuthUnavailable):
			status = http.StatusServiceUnavailable
			message = "Layanan login belum tersedia. Periksa koneksi database."
			log.Printf("login gagal: %v", err)
		case errors.Is(err, service.ErrInvalidCredentials):
		default:
			status = http.StatusInternalServerError
			message = "Terjadi kesalahan. Coba lagi."
			log.Printf("login error: %v", err)
		}

		c.HTML(status, "login", loginPageData{
			Title: "Masuk Kerja — Kedai Rimbun",
			Error: message,
			Next:  next,
			CSRF:  middleware.CSRFFor(c),
		})
		return
	}

	h.setSessionCookie(c, token)
	middleware.ClearCSRFCookie(c, h.isVercel)

	target := next
	if target == "" {
		target = homeForRole(user.Role)
	}
	c.Redirect(http.StatusSeeOther, target)
}

// Logout menghapus cookie sesi dan CSRF.
func (h *AuthHandler) Logout(c *gin.Context) {
	h.clearSessionCookie(c)
	middleware.ClearCSRFCookie(c, h.isVercel)
	c.Redirect(http.StatusSeeOther, "/login")
}

// Staff menampilkan halaman sementara setelah login berhasil.
func (h *AuthHandler) Staff(c *gin.Context) {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "staff", staffPageData{
		Title: "Dashboard Staf — Kedai Rimbun",
		User:  user,
		CSRF:  middleware.CSRFFor(c),
	})
}

// homeForRole menentukan halaman awal sesuai peran staf.
func homeForRole(role string) string {
	switch role {
	case model.RoleKasir:
		return "/kasir"
	case model.RoleBarista:
		return "/kds/bar"
	case model.RoleKoki:
		return "/kds/dapur"
	default:
		return "/staff"
	}
}

func (h *AuthHandler) setSessionCookie(c *gin.Context, token string) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   middleware.IsSecure(c, h.isVercel),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(service.SessionTTL.Seconds()),
	})
}

func (h *AuthHandler) clearSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   middleware.IsSecure(c, h.isVercel),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

// safeNext hanya mengizinkan path lokal agar tidak menjadi open redirect.
func safeNext(next string) string {
	if next == "" {
		return ""
	}

	u, err := url.Parse(next)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(u.Path, "/") {
		return ""
	}
	if strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, `\`) {
		return ""
	}
	if u.Path == "/login" || u.Path == "/logout" {
		return ""
	}

	return u.RequestURI()
}
