package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/service"
)

func newPOSAPIRouter(t *testing.T) (*gin.Engine, *service.POSService) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	svc := newPOSService()
	h := NewPOSHandler(svc)

	kasir := &model.User{ID: 2, Nama: "Naya", Role: model.RoleKasir, Aktif: true}
	barista := &model.User{ID: 3, Nama: "Bagas", Role: model.RoleBarista, Aktif: true}

	withUser := func(user *model.User) gin.HandlerFunc {
		return func(c *gin.Context) {
			c.Set(middleware.ContextUserKey, user)
			c.Set(middleware.CSRFContextKey, "test-csrf")
			c.Next()
		}
	}

	r := gin.New()
	r.GET("/api/menu", withUser(kasir), h.Menu)
	r.POST("/api/orders", withUser(kasir), h.CreateOrder)
	r.GET("/api/orders", withUser(kasir), h.Orders)
	r.GET("/api/kds", withUser(barista), h.KDS)
	r.POST("/api/kds/items/:id/status", withUser(barista), h.UpdateItemStatus)
	r.POST("/api/orders/:id/status", withUser(kasir), h.FinishOrder)
	r.POST("/api/orders/:id/refund", withUser(kasir), h.RefundOrder)
	return r, svc
}

func doJSON(t *testing.T, r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAPIMenu(t *testing.T) {
	r, _ := newPOSAPIRouter(t)

	w := doJSON(t, r, http.MethodGet, "/api/menu", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var payload struct {
		Items []struct {
			ID     int64 `json:"id"`
			Groups []struct {
				ID      int64 `json:"id"`
				Options []struct {
					ID int64 `json:"id"`
				} `json:"options"`
			} `json:"groups"`
		} `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("respons bukan JSON valid: %v", err)
	}
	if len(payload.Items) != 8 {
		t.Fatalf("jumlah item = %d, want 8", len(payload.Items))
	}
	if len(payload.Items[0].Groups) != 2 {
		t.Fatalf("grup opsi item pertama = %d, want 2", len(payload.Items[0].Groups))
	}
}

func TestAPICreateOrderDanKDS(t *testing.T) {
	r, _ := newPOSAPIRouter(t)

	body := `{"metode":"tunai","diterima":50000,"items":[{"menu_item_id":1,"qty":2,"option_ids":[3,6]}]}`
	w := doJSON(t, r, http.MethodPost, "/api/orders", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", w.Code, w.Body.String())
	}

	var created struct {
		OrderID    int64  `json:"order_id"`
		NomorLabel string `json:"nomor_label"`
		Total      int64  `json:"total"`
		Kembalian  int64  `json:"kembalian"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("respons bukan JSON valid: %v", err)
	}
	if created.NomorLabel != "KSR-001" {
		t.Errorf("nomor_label = %q, want KSR-001", created.NomorLabel)
	}
	if created.Total != 46000 {
		t.Errorf("total = %d, want 46000", created.Total)
	}
	if created.Kembalian != 4000 {
		t.Errorf("kembalian = %d, want 4000", created.Kembalian)
	}

	kds := doJSON(t, r, http.MethodGet, "/api/kds?station=bar", "")
	if kds.Code != http.StatusOK {
		t.Fatalf("GET /api/kds = %d, want 200", kds.Code)
	}
	var queue struct {
		Orders []struct {
			Items []struct {
				ID     int64    `json:"id"`
				Qty    int      `json:"qty"`
				Opsi   []string `json:"opsi"`
				Status string   `json:"status"`
			} `json:"items"`
		} `json:"orders"`
	}
	if err := json.Unmarshal(kds.Body.Bytes(), &queue); err != nil {
		t.Fatalf("respons KDS bukan JSON valid: %v", err)
	}
	if len(queue.Orders) != 1 || len(queue.Orders[0].Items) != 1 {
		t.Fatalf("antrean = %+v, want 1 order 1 item", queue.Orders)
	}
	item := queue.Orders[0].Items[0]
	if item.Qty != 2 || item.Status != model.OrderItemStatusAntri {
		t.Errorf("item = %+v, want qty 2 antri", item)
	}
	if len(item.Opsi) != 2 {
		t.Errorf("opsi = %v, want 2 pilihan", item.Opsi)
	}

	status := doJSON(t, r, http.MethodPost, "/api/kds/items/"+strconv.FormatInt(item.ID, 10)+"/status", `{"status":"siap"}`)
	if status.Code != http.StatusOK {
		t.Fatalf("update status = %d, want 200: %s", status.Code, status.Body.String())
	}

	kosong := doJSON(t, r, http.MethodGet, "/api/kds?station=bar", "")
	var after struct {
		Orders []json.RawMessage `json:"orders"`
	}
	if err := json.Unmarshal(kosong.Body.Bytes(), &after); err != nil {
		t.Fatalf("respons KDS bukan JSON valid: %v", err)
	}
	if len(after.Orders) != 0 {
		t.Errorf("antrean bar setelah siap = %d, want 0", len(after.Orders))
	}

	finish := doJSON(t, r, http.MethodPost, "/api/orders/"+strconv.FormatInt(created.OrderID, 10)+"/status", `{}`)
	if finish.Code != http.StatusOK {
		t.Fatalf("finish order = %d, want 200: %s", finish.Code, finish.Body.String())
	}
}

func TestAPIRefundOrder(t *testing.T) {
	r, svc := newPOSAPIRouter(t)

	created, err := svc.CreateOrder(context.Background(), service.CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items:    []service.CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}}},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}

	kosong := doJSON(t, r, http.MethodPost, "/api/orders/"+strconv.FormatInt(created.OrderID, 10)+"/refund", `{"alasan":"  "}`)
	if kosong.Code != http.StatusBadRequest {
		t.Fatalf("alasan kosong = %d, want 400: %s", kosong.Code, kosong.Body.String())
	}

	w := doJSON(t, r, http.MethodPost, "/api/orders/"+strconv.FormatInt(created.OrderID, 10)+"/refund", `{"alasan":"salah pesan"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("refund = %d, want 200: %s", w.Code, w.Body.String())
	}
	var view struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil {
		t.Fatalf("respons refund bukan JSON valid: %v", err)
	}
	if view.Status != model.OrderStatusDibatalkan {
		t.Errorf("status = %q, want dibatalkan", view.Status)
	}

	lagi := doJSON(t, r, http.MethodPost, "/api/orders/"+strconv.FormatInt(created.OrderID, 10)+"/refund", `{"alasan":"lagi"}`)
	if lagi.Code != http.StatusConflict {
		t.Errorf("refund kedua = %d, want 409: %s", lagi.Code, lagi.Body.String())
	}
}

func TestAPICreateOrderOpsiWajib(t *testing.T) {
	r, _ := newPOSAPIRouter(t)

	body := `{"metode":"tunai","diterima":50000,"items":[{"menu_item_id":1,"qty":1,"option_ids":[]}]}`
	w := doJSON(t, r, http.MethodPost, "/api/orders", body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "opsi wajib") {
		t.Errorf("body = %s, want pesan opsi wajib", w.Body.String())
	}
}

func TestAPICreateOrderUangKurang(t *testing.T) {
	r, _ := newPOSAPIRouter(t)

	body := `{"metode":"tunai","diterima":1000,"items":[{"menu_item_id":1,"qty":1,"option_ids":[3]}]}`
	w := doJSON(t, r, http.MethodPost, "/api/orders", body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "kurang") {
		t.Errorf("body = %s, want pesan uang kurang", w.Body.String())
	}
}

func TestAPIOrdersAktifDanRiwayat(t *testing.T) {
	r, svc := newPOSAPIRouter(t)

	created, err := svc.CreateOrder(context.Background(), service.CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items:    []service.CreateOrderItemInput{{MenuItemID: 1, Qty: 2, OptionIDs: []int64{3, 6}}},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}

	aktif := doJSON(t, r, http.MethodGet, "/api/orders?scope=active", "")
	if aktif.Code != http.StatusOK {
		t.Fatalf("GET pesanan aktif = %d, want 200: %s", aktif.Code, aktif.Body.String())
	}
	var list struct {
		Scope  string `json:"scope"`
		Orders []struct {
			OrderID int64                   `json:"order_id"`
			Status  string                  `json:"status"`
			Total   int64                   `json:"total"`
			Items   []service.OrderItemView `json:"items"`
		} `json:"orders"`
		Ringkasan json.RawMessage `json:"ringkasan"`
	}
	if err := json.Unmarshal(aktif.Body.Bytes(), &list); err != nil {
		t.Fatalf("respons aktif bukan JSON valid: %v", err)
	}
	if list.Scope != service.OrderScopeActive || len(list.Orders) != 1 {
		t.Fatalf("respons aktif = %+v, want 1 pesanan aktif", list)
	}
	if list.Orders[0].OrderID != created.OrderID || list.Orders[0].Total != created.Total {
		t.Errorf("pesanan aktif = %+v, want id %d total %d", list.Orders[0], created.OrderID, created.Total)
	}
	if len(list.Orders[0].Items) != 1 || len(list.Orders[0].Items[0].Opsi) != 2 {
		t.Errorf("item aktif = %+v, want 1 item dengan 2 opsi", list.Orders[0].Items)
	}
	if string(list.Ringkasan) != "" && string(list.Ringkasan) != "null" {
		t.Errorf("ringkasan aktif = %s, want kosong", list.Ringkasan)
	}

	hari := time.Now().In(time.FixedZone("WIB", 7*60*60)).Format("2006-01-02")
	riwayat := doJSON(t, r, http.MethodGet, "/api/orders?scope=history&date="+hari, "")
	if riwayat.Code != http.StatusOK {
		t.Fatalf("GET riwayat = %d, want 200: %s", riwayat.Code, riwayat.Body.String())
	}
	var history struct {
		Tanggal   string            `json:"tanggal"`
		Orders    []json.RawMessage `json:"orders"`
		Ringkasan struct {
			JumlahPesanan int   `json:"jumlah_pesanan"`
			Total         int64 `json:"total"`
			Tunai         int64 `json:"tunai"`
			QRIS          int64 `json:"qris"`
			Dibatalkan    int   `json:"dibatalkan"`
		} `json:"ringkasan"`
	}
	if err := json.Unmarshal(riwayat.Body.Bytes(), &history); err != nil {
		t.Fatalf("respons riwayat bukan JSON valid: %v", err)
	}
	if history.Tanggal != hari || len(history.Orders) != 1 {
		t.Fatalf("riwayat = %+v, want tanggal %s dengan 1 pesanan", history, hari)
	}
	if history.Ringkasan.JumlahPesanan != 1 || history.Ringkasan.Total != created.Total || history.Ringkasan.Tunai != created.Total {
		t.Errorf("ringkasan = %+v, want 1 pesanan tunai %d", history.Ringkasan, created.Total)
	}

	if w := doJSON(t, r, http.MethodGet, "/api/orders?scope=semua", ""); w.Code != http.StatusBadRequest {
		t.Errorf("scope tidak valid = %d, want 400", w.Code)
	}
	if w := doJSON(t, r, http.MethodGet, "/api/orders?scope=history&date=2026-02-31", ""); w.Code != http.StatusBadRequest {
		t.Errorf("tanggal tidak valid = %d, want 400", w.Code)
	}
}
