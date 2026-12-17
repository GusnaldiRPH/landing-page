package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/service"
)

// POSProvider adalah bagian POSService yang dibutuhkan handler HTTP.
type POSProvider interface {
	Menu(ctx context.Context) (model.MenuData, error)
	NextLabel(ctx context.Context, now time.Time) string
	CreateOrder(ctx context.Context, in service.CreateOrderInput, kasirID int64) (*service.CreateOrderResult, error)
	KDS(ctx context.Context, station string) ([]service.KDSOrder, error)
	ListOrders(ctx context.Context, scope, tanggal string) (*service.OrderList, error)
	ItemStation(ctx context.Context, itemID int64) (string, bool)
	UpdateItemStatus(ctx context.Context, itemID int64, status string) (*service.KDSOrder, error)
	FinishOrder(ctx context.Context, orderID int64) (*service.KDSOrder, error)
	RefundOrder(ctx context.Context, orderID int64, alasan string, userID int64) (*service.OrderView, error)
}

// POSHandler melayani endpoint JSON layar kasir dan KDS.
type POSHandler struct {
	pos POSProvider
}

// NewPOSHandler membuat handler JSON POS.
func NewPOSHandler(pos POSProvider) *POSHandler {
	return &POSHandler{pos: pos}
}

// Menu mengembalikan kategori, menu beserta opsi, dan daftar meja.
func (h *POSHandler) Menu(c *gin.Context) {
	menu, err := h.pos.Menu(c.Request.Context())
	if err != nil {
		log.Printf("api menu: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memuat menu"})
		return
	}
	c.JSON(http.StatusOK, buildMenuResponse(menu))
}

// CreateOrder membuat pesanan baru dari keranjang kasir.
func (h *POSHandler) CreateOrder(c *gin.Context) {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var input service.CreateOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}

	result, err := h.pos.CreateOrder(c.Request.Context(), input, user.ID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

// Orders mengembalikan pesanan aktif atau riwayat satu tanggal untuk kasir.
func (h *POSHandler) Orders(c *gin.Context) {
	scope := strings.TrimSpace(c.DefaultQuery("scope", service.OrderScopeActive))
	tanggal := strings.TrimSpace(c.Query("date"))

	list, err := h.pos.ListOrders(c.Request.Context(), scope, tanggal)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, list)
}

// KDS mengembalikan antrean pesanan untuk stasiun tertentu.
func (h *POSHandler) KDS(c *gin.Context) {
	station := strings.TrimSpace(c.Query("station"))
	orders, err := h.pos.KDS(c.Request.Context(), station)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

// UpdateItemStatus memproses atau menyiapkan satu item di KDS.
func (h *POSHandler) UpdateItemStatus(c *gin.Context) {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	itemID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || itemID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id item tidak valid"})
		return
	}

	station, found := h.pos.ItemStation(c.Request.Context(), itemID)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": service.ErrItemTidakDitemukan.Error()})
		return
	}
	if !bolehStasiun(user.Role, station) {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}

	order, err := h.pos.UpdateItemStatus(c.Request.Context(), itemID, body.Status)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, order)
}

// FinishOrder menandai pesanan siap sebagai selesai.
func (h *POSHandler) FinishOrder(c *gin.Context) {
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || orderID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id pesanan tidak valid"})
		return
	}

	order, err := h.pos.FinishOrder(c.Request.Context(), orderID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, order)
}

// RefundOrder membatalkan pesanan yang sudah dibayar dan menandai pembayarannya
// sebagai refund. Alasan wajib diisi.
func (h *POSHandler) RefundOrder(c *gin.Context) {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || orderID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id pesanan tidak valid"})
		return
	}

	var input struct {
		Alasan string `json:"alasan"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}

	order, err := h.pos.RefundOrder(c.Request.Context(), orderID, input.Alasan, user.ID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, order)
}

func bolehStasiun(role, station string) bool {
	switch role {
	case model.RoleAdmin:
		return true
	case model.RoleBarista:
		return station == model.StationBar
	case model.RoleKoki:
		return station == model.StationDapur
	default:
		return false
	}
}

// writeError menulis respons error. Kesalahan server (termasuk database) hanya
// dicatat di log; klien menerima pesan umum agar detail internal tidak bocor.
func writeError(c *gin.Context, err error) {
	status := posStatus(err)
	if status == http.StatusInternalServerError {
		log.Printf("pos api: %v", err)
		c.JSON(status, gin.H{"error": "terjadi kesalahan pada server"})
		return
	}
	c.JSON(status, gin.H{"error": err.Error()})
}

func posStatus(err error) int {
	switch {
	case errors.Is(err, service.ErrKeranjangKosong),
		errors.Is(err, service.ErrJumlahTidakValid),
		errors.Is(err, service.ErrOpsiWajib),
		errors.Is(err, service.ErrOpsiTidakValid),
		errors.Is(err, service.ErrMetodeTidakValid),
		errors.Is(err, service.ErrPembayaranTidakCukup),
		errors.Is(err, service.ErrStasiunTidakValid),
		errors.Is(err, service.ErrStatusTidakValid),
		errors.Is(err, service.ErrScopeTidakValid),
		errors.Is(err, service.ErrTanggalTidakValid),
		errors.Is(err, service.ErrAlasanRefundTidakValid):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrRefundTidakBoleh):
		return http.StatusConflict
	case errors.Is(err, service.ErrMenuTidakTersedia),
		errors.Is(err, service.ErrItemTidakDitemukan),
		errors.Is(err, service.ErrOrderTidakDitemukan):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
