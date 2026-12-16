package handler

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/service"
)

// AdminProvider adalah bagian layanan yang dibutuhkan dashboard admin.
type AdminProvider interface {
	Summary(ctx context.Context, now time.Time) (*service.SalesSummary, error)
	SummaryForDate(ctx context.Context, tanggal string) (*service.SalesSummary, error)
	Menu(ctx context.Context) (model.MenuData, error)
	CreateMenu(ctx context.Context, in service.MenuItemInput) (*model.MenuItem, error)
	UpdateMenu(ctx context.Context, id int64, in service.MenuItemInput) (*model.MenuItem, error)
	SetMenuStatus(ctx context.Context, id int64, tersedia, aktif *bool) error
	UploadMenuImage(ctx context.Context, id int64, data []byte) (string, error)
	DeleteMenuImage(ctx context.Context, id int64) error
	CreateCategory(ctx context.Context, in service.CategoryInput) (*model.Category, error)
	UpdateCategory(ctx context.Context, id int64, in service.CategoryInput) (*model.Category, error)
	DeleteCategory(ctx context.Context, id int64) error
	Users(ctx context.Context) ([]*model.User, error)
	CreateStaff(ctx context.Context, in service.StaffInput) (*model.User, error)
	UpdateStaff(ctx context.Context, id int64, in service.StaffInput, actorID int64) (*model.User, error)
	ResetPIN(ctx context.Context, id int64, pin string) error
	Report(ctx context.Context, from, to string) (*service.SalesReport, error)
	RangeOrders(ctx context.Context, from, to string) ([]service.OrderView, error)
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
	Title      string
	User       *model.User
	CSRF       string
	Greeting   string
	Tanggal    string
	TanggalISO string
	Active     string
}

type staffResponse struct {
	ID       int64  `json:"id"`
	Nama     string `json:"nama"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Aktif    bool   `json:"aktif"`
}

// Dashboard merender halaman ringkasan admin.
func (h *AdminHandler) Dashboard(c *gin.Context) {
	h.render(c, "admin", "Dashboard Admin — Kedai Rimbun", "ringkasan")
}

// MenuPage merender halaman pengelolaan menu.
func (h *AdminHandler) MenuPage(c *gin.Context) {
	h.render(c, "admin_menu", "Kelola Menu — Kedai Rimbun", "menu")
}

// StaffPage merender halaman pengelolaan staf.
func (h *AdminHandler) StaffPage(c *gin.Context) {
	h.render(c, "admin_staf", "Kelola Staf — Kedai Rimbun", "staf")
}

// ReportPage merender halaman laporan penjualan.
func (h *AdminHandler) ReportPage(c *gin.Context) {
	h.render(c, "admin_laporan", "Laporan — Kedai Rimbun", "laporan")
}

func (h *AdminHandler) render(c *gin.Context, templateName, title, active string) {
	user, ok := middleware.UserFromContext(c)
	if !ok {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	now := time.Now().In(wib)
	c.Header("Cache-Control", "no-store")
	c.HTML(http.StatusOK, templateName, adminPageData{
		Title:      title,
		User:       user,
		CSRF:       middleware.CSRFFor(c),
		Greeting:   greeting(now),
		Tanggal:    formatTanggal(now),
		TanggalISO: now.Format("2006-01-02"),
		Active:     active,
	})
}

// Summary mengembalikan ringkasan penjualan satu hari dalam JSON.
func (h *AdminHandler) Summary(c *gin.Context) {
	tanggal := c.Query("date")
	var (
		summary *service.SalesSummary
		err     error
	)
	if tanggal != "" {
		summary, err = h.svc.SummaryForDate(c.Request.Context(), tanggal)
	} else {
		summary, err = h.svc.Summary(c.Request.Context(), time.Now().In(wib))
	}
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, summary)
}

// AdminMenu mengembalikan seluruh menu termasuk yang nonaktif.
func (h *AdminHandler) AdminMenu(c *gin.Context) {
	menu, err := h.svc.Menu(c.Request.Context())
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, buildMenuResponse(menu))
}

// CreateMenu menambahkan menu baru.
func (h *AdminHandler) CreateMenu(c *gin.Context) {
	var input service.MenuItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}
	item, err := h.svc.CreateMenu(c.Request.Context(), input)
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

// UpdateMenu mengubah menu.
func (h *AdminHandler) UpdateMenu(c *gin.Context) {
	id, ok := adminIDParam(c)
	if !ok {
		return
	}
	var input service.MenuItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}
	item, err := h.svc.UpdateMenu(c.Request.Context(), id, input)
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

// SetMenuStatus mengubah status tersedia/aktif menu.
func (h *AdminHandler) SetMenuStatus(c *gin.Context) {
	id, ok := adminIDParam(c)
	if !ok {
		return
	}
	var body struct {
		Tersedia *bool `json:"tersedia"`
		Aktif    *bool `json:"aktif"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}
	if err := h.svc.SetMenuStatus(c.Request.Context(), id, body.Tersedia, body.Aktif); err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// UploadMenuImage menerima foto menu (multipart, field "gambar").
func (h *AdminHandler) UploadMenuImage(c *gin.Context) {
	id, ok := adminIDParam(c)
	if !ok {
		return
	}

	// Batasi pembacaan body agar unggahan raksasa tidak memakan memori.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, service.MaxGambarBytes+1<<20)
	file, err := c.FormFile("gambar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "berkas gambar tidak ditemukan"})
		return
	}
	if file.Size > service.MaxGambarBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": service.ErrGambarTerlaluBesar.Error()})
		return
	}
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gagal membaca berkas gambar"})
		return
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, service.MaxGambarBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gagal membaca berkas gambar"})
		return
	}

	mime, err := h.svc.UploadMenuImage(c.Request.Context(), id, data)
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "mime": mime})
}

// DeleteMenuImage menghapus foto menu.
func (h *AdminHandler) DeleteMenuImage(c *gin.Context) {
	id, ok := adminIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteMenuImage(c.Request.Context(), id); err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// Categories mengembalikan daftar kategori menu.
func (h *AdminHandler) Categories(c *gin.Context) {
	menu, err := h.svc.Menu(c.Request.Context())
	if err != nil {
		writeAdminError(c, err)
		return
	}
	categories := make([]categoryResponse, 0, len(menu.Categories))
	for _, category := range menu.Categories {
		categories = append(categories, categoryResponse{
			ID:     category.ID,
			Nama:   category.Nama,
			Urutan: category.Urutan,
		})
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"categories": categories})
}

// CreateCategory menambahkan kategori.
func (h *AdminHandler) CreateCategory(c *gin.Context) {
	var input service.CategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}
	category, err := h.svc.CreateCategory(c.Request.Context(), input)
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusCreated, category)
}

// UpdateCategory mengubah kategori.
func (h *AdminHandler) UpdateCategory(c *gin.Context) {
	id, ok := adminIDParam(c)
	if !ok {
		return
	}
	var input service.CategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}
	category, err := h.svc.UpdateCategory(c.Request.Context(), id, input)
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, category)
}

// DeleteCategory menghapus kategori.
func (h *AdminHandler) DeleteCategory(c *gin.Context) {
	id, ok := adminIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteCategory(c.Request.Context(), id); err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// Users mengembalikan daftar staf tanpa hash PIN.
func (h *AdminHandler) Users(c *gin.Context) {
	users, err := h.svc.Users(c.Request.Context())
	if err != nil {
		writeAdminError(c, err)
		return
	}
	out := make([]staffResponse, 0, len(users))
	for _, user := range users {
		if user == nil {
			continue
		}
		out = append(out, staffResponse{
			ID:       user.ID,
			Nama:     user.Nama,
			Username: user.Username,
			Role:     user.Role,
			Aktif:    user.Aktif,
		})
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"users": out})
}

// CreateUser menambahkan staf baru.
func (h *AdminHandler) CreateUser(c *gin.Context) {
	var input service.StaffInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}
	user, err := h.svc.CreateStaff(c.Request.Context(), input)
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusCreated, staffResponse{
		ID:       user.ID,
		Nama:     user.Nama,
		Username: user.Username,
		Role:     user.Role,
		Aktif:    user.Aktif,
	})
}

// UpdateUser mengubah data staf.
func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, ok := adminIDParam(c)
	if !ok {
		return
	}
	actor, ok := middleware.UserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var input service.StaffInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}
	user, err := h.svc.UpdateStaff(c.Request.Context(), id, input, actor.ID)
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, staffResponse{
		ID:       user.ID,
		Nama:     user.Nama,
		Username: user.Username,
		Role:     user.Role,
		Aktif:    user.Aktif,
	})
}

// ResetPIN mengganti PIN staf.
func (h *AdminHandler) ResetPIN(c *gin.Context) {
	id, ok := adminIDParam(c)
	if !ok {
		return
	}
	var body struct {
		PIN string `json:"pin"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format permintaan tidak valid"})
		return
	}
	if err := h.svc.ResetPIN(c.Request.Context(), id, body.PIN); err != nil {
		writeAdminError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// Report mengembalikan laporan rentang tanggal.
func (h *AdminHandler) Report(c *gin.Context) {
	report, err := h.svc.Report(c.Request.Context(), c.Query("from"), c.Query("to"))
	if err != nil {
		writeAdminError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, report)
}

// ExportReport mengunduh laporan pesanan rentang tanggal sebagai CSV.
func (h *AdminHandler) ExportReport(c *gin.Context) {
	from := c.Query("from")
	to := c.Query("to")
	orders, err := h.svc.RangeOrders(c.Request.Context(), from, to)
	if err != nil {
		writeAdminError(c, err)
		return
	}

	if from == "" {
		from = time.Now().In(wib).Format("2006-01-02")
	}
	if to == "" {
		to = from
	}

	filename := fmt.Sprintf("laporan-kedai-rimbun-%s_%s.csv", from, to)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("Cache-Control", "no-store")

	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	_ = writer.Write([]string{"tanggal", "jam", "nomor", "pelanggan", "tipe", "metode", "status", "total"})
	for _, order := range orders {
		waktu := order.DibuatPada.In(wib)
		_ = writer.Write([]string{
			waktu.Format("2006-01-02"),
			waktu.Format("15:04"),
			order.NomorLabel,
			order.NamaPelanggan,
			orderTipeLabel(order.Tipe),
			orderMetodeLabel(order.Metode),
			orderStatusLabel(order.Status),
			strconv.FormatInt(order.Total, 10),
		})
	}
	if err := writer.Error(); err != nil {
		log.Printf("export laporan: %v", err)
	}
}

func adminIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id tidak valid"})
		return 0, false
	}
	return id, true
}

func writeAdminError(c *gin.Context, err error) {
	status := adminStatus(err)
	if status == http.StatusInternalServerError {
		log.Printf("admin api: %v", err)
		c.JSON(status, gin.H{"error": "terjadi kesalahan pada server"})
		return
	}
	c.JSON(status, gin.H{"error": err.Error()})
}

func adminStatus(err error) int {
	switch {
	case errors.Is(err, service.ErrAdminValidasi),
		errors.Is(err, service.ErrAdminRentang):
		return http.StatusBadRequest
	case errors.Is(err, service.ErrAdminTidakDitemukan):
		return http.StatusNotFound
	case errors.Is(err, service.ErrAdminDuplikat),
		errors.Is(err, service.ErrAdminKategoriDipakai),
		errors.Is(err, service.ErrAdminAdminTerakhir),
		errors.Is(err, service.ErrAdminDiriSendiri):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func orderTipeLabel(tipe string) string {
	switch tipe {
	case model.OrderTypeDineIn:
		return "Dine in"
	case model.OrderTypeTakeAway:
		return "Bawa pulang"
	default:
		return tipe
	}
}

func orderMetodeLabel(metode string) string {
	switch metode {
	case model.PaymentMethodTunai:
		return "Tunai"
	case model.PaymentMethodQRIS:
		return "QRIS"
	case model.PaymentMethodEWallet:
		return "E-Wallet"
	case model.PaymentMethodTransfer:
		return "Transfer"
	default:
		return metode
	}
}

func orderStatusLabel(status string) string {
	switch status {
	case model.OrderStatusMenungguPembayaran:
		return "Menunggu bayar"
	case model.OrderStatusDibayar:
		return "Dibayar"
	case model.OrderStatusDiproses:
		return "Diproses"
	case model.OrderStatusSiap:
		return "Siap diambil"
	case model.OrderStatusSelesai:
		return "Selesai"
	case model.OrderStatusDibatalkan:
		return "Dibatalkan"
	default:
		return status
	}
}
