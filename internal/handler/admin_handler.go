package handler

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/service"
)

// AdminProvider adalah bagian layanan yang dibutuhkan dashboard admin.
type AdminProvider interface {
	Summary(ctx context.Context, now time.Time) (*service.SalesSummary, error)
}

// AdminHandler melayani halaman dan API dashboard admin.
type AdminHandler struct {
	svc AdminProvider
}

// NewAdminHandler membuat handler dashboard admin.
func NewAdminHandler(svc AdminProvider) *AdminHandler {
	return &AdminHandler{svc: svc}
}

type adminPageData struct {
	Title    string
	User     *model.User
	CSRF     string
	Greeting string
	Tanggal  string
}

// Index merender dashboard admin.
func (h *AdminHandler) Index(c *gin.Context) {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	now := time.Now().In(wib)
	c.Header("Cache-Control", "no-store")
	c.HTML(http.StatusOK, "admin", adminPageData{
		Title:    "Dashboard Admin — Kedai Rimbun",
		User:     user,
		CSRF:     middleware.CSRFFor(c),
		Greeting: greeting(now),
		Tanggal:  formatTanggal(now),
	})
}

// Summary mengembalikan ringkasan penjualan hari ini dalam JSON.
func (h *AdminHandler) Summary(c *gin.Context) {
	summary, err := h.svc.Summary(c.Request.Context(), time.Now().In(wib))
	if err != nil {
		log.Printf("admin summary: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memuat ringkasan"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, summary)
}