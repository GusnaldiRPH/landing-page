package middleware

import "github.com/gin-gonic/gin"

const (
	// SessionCookieName adalah nama cookie sesi staf.
	SessionCookieName = "kedai_session"

	// ContextUserKey menyimpan *model.User hasil autentikasi di context Gin.
	ContextUserKey = "auth_user"
)

// IsSecure menentukan apakah cookie boleh diberi atribut Secure.
// Vercel menangani TLS di proxy, jadi koneksi ke aplikasi bisa berupa HTTP.
func IsSecure(c *gin.Context, isVercel bool) bool {
	return isVercel || c.Request.TLS != nil || c.Request.Header.Get("X-Forwarded-Proto") == "https"
}
