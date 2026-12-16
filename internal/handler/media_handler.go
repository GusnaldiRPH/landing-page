package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/model"
)

// MenuImageProvider menyediakan foto menu untuk endpoint media publik.
type MenuImageProvider interface {
	MenuImage(ctx context.Context, menuItemID int64) (*model.MenuImage, error)
}

// MediaHandler menyajikan foto menu yang tersimpan di database.
type MediaHandler struct {
	images MenuImageProvider
}

// NewMediaHandler membuat handler media dengan penyedia foto menu.
func NewMediaHandler(images MenuImageProvider) *MediaHandler {
	return &MediaHandler{images: images}
}

// MenuImage menyajikan byte foto menu. URL memakai query versi sehingga hasil
// lama dapat di-cache selamanya tanpa risiko foto basi.
func (h *MediaHandler) MenuImage(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.Status(http.StatusNotFound)
		return
	}

	img, err := h.images.MenuImage(c.Request.Context(), id)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	if img == nil || len(img.Data) == 0 {
		c.Status(http.StatusNotFound)
		return
	}

	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, img.Mime, img.Data)
}
