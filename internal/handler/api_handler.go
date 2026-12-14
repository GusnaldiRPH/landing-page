package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/database"
)

// APIHandler melayani endpoint JSON dan health check.
type APIHandler struct {
	db *database.DB
}

// NewAPIHandler membuat handler API dengan pool database opsional.
func NewAPIHandler(db *database.DB) *APIHandler {
	return &APIHandler{db: db}
}

// Healthz melaporkan status aplikasi dan database.
// Tanpa database, endpoint tetap mengembalikan "ok" agar landing publik tidak terganggu.
func (h *APIHandler) Healthz(c *gin.Context) {
	if h.db == nil {
		c.String(http.StatusOK, "ok")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		c.String(http.StatusServiceUnavailable, "db: %v", err)
		return
	}

	c.String(http.StatusOK, "ok db=up")
}
