package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
)

// KDSHandler melayani layar barista dan koki.
type KDSHandler struct {
	pos POSProvider
}

// NewKDSHandler membuat handler layar KDS.
func NewKDSHandler(pos POSProvider) *KDSHandler {
	return &KDSHandler{pos: pos}
}

type kdsPageData struct {
	Title        string
	User         *model.User
	CSRF         string
	Station      string
	StationLabel string
	Greeting     string
	Tanggal      string
}

// Index merender layar KDS untuk stasiun tertentu.
func (h *KDSHandler) Index(station string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFromContext(c)
		if !ok {
			c.Redirect(http.StatusFound, "/login")
			return
		}

		now := time.Now().In(wib)
		label := "Barista"
		title := "Bar — Kedai Rimbun"
		if station == model.StationDapur {
			label = "Dapur"
			title = "Dapur — Kedai Rimbun"
		}

		c.HTML(http.StatusOK, "kds", kdsPageData{
			Title:        title,
			User:         user,
			CSRF:         middleware.CSRFFor(c),
			Station:      station,
			StationLabel: label,
			Greeting:     greeting(now),
			Tanggal:      formatTanggal(now),
		})
	}
}
