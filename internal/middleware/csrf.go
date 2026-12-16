package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	// CSRFCookieName adalah cookie pembawa token double-submit.
	CSRFCookieName = "kedai_csrf"

	// CSRFContextKey menyimpan token CSRF untuk dirender ke form.
	CSRFContextKey = "csrf_token"

	csrfFormKey      = "csrf_token"
	csrfHeaderName   = "X-CSRF-Token"
	csrfTokenBytes   = 32
	csrfCookieMaxAge = 8 * 60 * 60
)

// CSRF menyiapkan token pada GET dan memvalidasinya pada POST.
func CSRF(isVercel bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			token, err := c.Cookie(CSRFCookieName)
			if err != nil || token == "" {
				token, err = newCSRFToken()
				if err != nil {
					c.AbortWithStatus(http.StatusInternalServerError)
					return
				}
				http.SetCookie(c.Writer, &http.Cookie{
					Name:     CSRFCookieName,
					Value:    token,
					Path:     "/",
					HttpOnly: true,
					Secure:   IsSecure(c, isVercel),
					SameSite: http.SameSiteLaxMode,
					MaxAge:   csrfCookieMaxAge,
				})
			}

			c.Set(CSRFContextKey, token)
			c.Next()
			return
		}

		cookie, err := c.Cookie(CSRFCookieName)
		if err != nil || cookie == "" {
			rejectCSRF(c)
			return
		}

		// Jangan mem-parse body multipart di sini: unggahan berkas memakai
		// header X-CSRF-Token agar isi body tidak dibaca dua kali.
		var formToken string
		if !strings.HasPrefix(c.ContentType(), "multipart/") {
			formToken = c.PostForm(csrfFormKey)
		}
		if formToken == "" {
			formToken = c.GetHeader(csrfHeaderName)
		}
		if subtle.ConstantTimeCompare([]byte(cookie), []byte(formToken)) != 1 {
			rejectCSRF(c)
			return
		}

		c.Set(CSRFContextKey, cookie)
		c.Next()
	}
}

// CSRFFor mengambil token CSRF yang sudah disiapkan middleware.
func CSRFFor(c *gin.Context) string {
	return c.GetString(CSRFContextKey)
}

// ClearCSRFCookie menghapus cookie CSRF setelah login/logout.
func ClearCSRFCookie(c *gin.Context, isVercel bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     CSRFCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   IsSecure(c, isVercel),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

func rejectCSRF(c *gin.Context) {
	c.String(http.StatusForbidden, "Permintaan ditolak: token CSRF tidak valid.")
	c.Abort()
}

func newCSRFToken() (string, error) {
	random := make([]byte, csrfTokenBytes)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(random), nil
}
