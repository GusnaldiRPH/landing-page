package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository/memory"
)

func newTestPOS() *POSService {
	return NewPOSService(memory.NewStore())
}

func TestCreateOrderTotalDanKembalian(t *testing.T) {
	svc := newTestPOS()
	ctx := context.Background()

	result, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items: []CreateOrderItemInput{
			{MenuItemID: 1, Qty: 2, OptionIDs: []int64{3, 6}},
		},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}

	if result.NomorLabel != "KSR-001" {
		t.Errorf("NomorLabel = %q, want KSR-001", result.NomorLabel)
	}
	if result.Total != 46000 {
		t.Errorf("Total = %d, want 46000", result.Total)
	}
	if result.Kembalian != 4000 {
		t.Errorf("Kembalian = %d, want 4000", result.Kembalian)
	}
	if result.Status != model.OrderStatusDibayar {
		t.Errorf("Status = %q, want dibayar", result.Status)
	}

	orders, err := svc.store.OrdersByDate(ctx, tanggalKey(time.Now()))
	if err != nil {
		t.Fatalf("OrdersByDate = %v", err)
	}
	if len(orders) != 1 {
		t.Fatalf("jumlah pesanan = %d, want 1", len(orders))
	}
	rec := orders[0]
	if rec.Payment == nil || rec.Payment.Status != model.PaymentStatusLunas {
		t.Errorf("payment = %+v, want lunas", rec.Payment)
	}
	if len(rec.Lines) != 1 || rec.Lines[0].Item.Qty != 2 {
		t.Errorf("lines = %+v, want 1 baris qty 2", rec.Lines)
	}
	if len(rec.Lines[0].Options) != 2 {
		t.Errorf("opsi = %d, want 2", len(rec.Lines[0].Options))
	}

	label := svc.NextLabel(ctx, time.Now())
	if label != "KSR-002" {
		t.Errorf("NextLabel = %q, want KSR-002", label)
	}
}

func TestCreateOrderValidasi(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name  string
		input CreateOrderInput
		want  error
	}{
		{
			name:  "keranjang kosong",
			input: CreateOrderInput{},
			want:  ErrKeranjangKosong,
		},
		{
			name:  "qty tidak valid",
			input: CreateOrderInput{Items: []CreateOrderItemInput{{MenuItemID: 1, Qty: 0, OptionIDs: []int64{3}}}},
			want:  ErrJumlahTidakValid,
		},
		{
			name:  "menu tidak ada",
			input: CreateOrderInput{Items: []CreateOrderItemInput{{MenuItemID: 999, Qty: 1}}},
			want:  ErrMenuTidakTersedia,
		},
		{
			name:  "opsi wajib belum dipilih",
			input: CreateOrderInput{Items: []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{6}}}},
			want:  ErrOpsiWajib,
		},
		{
			name:  "opsi tidak dikenal",
			input: CreateOrderInput{Items: []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3, 999}}}},
			want:  ErrOpsiTidakValid,
		},
		{
			name:  "metode tidak valid",
			input: CreateOrderInput{Metode: "bitcoin", Items: []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}}}},
			want:  ErrMetodeTidakValid,
		},
		{
			name:  "uang kurang",
			input: CreateOrderInput{Metode: model.PaymentMethodTunai, Diterima: 1000, Items: []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}}}},
			want:  ErrPembayaranTidakCukup,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newTestPOS()
			_, err := svc.CreateOrder(ctx, tc.input, 2)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestCreateOrderQRIS(t *testing.T) {
	svc := newTestPOS()

	result, err := svc.CreateOrder(context.Background(), CreateOrderInput{
		Metode:   model.PaymentMethodQRIS,
		Diterima: 1000,
		Items:    []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}}},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}
	if result.Kembalian != 0 {
		t.Errorf("Kembalian = %d, want 0", result.Kembalian)
	}
	if result.Total != 18000 {
		t.Errorf("Total = %d, want 18000", result.Total)
	}
}

func TestAlurKDSHinggaSelesai(t *testing.T) {
	svc := newTestPOS()
	ctx := context.Background()

	_, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 60000,
		Items: []CreateOrderItemInput{
			{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}},
			{MenuItemID: 7, Qty: 1},
		},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}

	bar, err := svc.KDS(ctx, model.StationBar)
	if err != nil {
		t.Fatalf("KDS bar = %v", err)
	}
	if len(bar) != 1 || len(bar[0].Items) != 1 {
		t.Fatalf("antrean bar = %+v, want 1 order 1 item", bar)
	}

	dapur, err := svc.KDS(ctx, model.StationDapur)
	if err != nil {
		t.Fatalf("KDS dapur = %v", err)
	}
	if len(dapur) != 1 || len(dapur[0].Items) != 1 {
		t.Fatalf("antrean dapur = %+v, want 1 order 1 item", dapur)
	}

	barItem := bar[0].Items[0].ID
	dapurItem := dapur[0].Items[0].ID
	orderID := bar[0].OrderID

	updated, err := svc.UpdateItemStatus(ctx, barItem, model.OrderItemStatusSiap)
	if err != nil {
		t.Fatalf("UpdateItemStatus bar = %v", err)
	}
	if updated.Status == model.OrderStatusSiap {
		t.Error("pesanan belum boleh siap karena item dapur belum siap")
	}

	if _, err := svc.UpdateItemStatus(ctx, dapurItem, model.OrderItemStatusSiap); err != nil {
		t.Fatalf("UpdateItemStatus dapur = %v", err)
	}

	barAgain, _ := svc.KDS(ctx, model.StationBar)
	dapurAgain, _ := svc.KDS(ctx, model.StationDapur)
	if len(barAgain) != 0 || len(dapurAgain) != 0 {
		t.Errorf("antrean setelah siap = bar %d, dapur %d; want 0 0", len(barAgain), len(dapurAgain))
	}

	selesai, err := svc.FinishOrder(ctx, orderID)
	if err != nil {
		t.Fatalf("FinishOrder = %v", err)
	}
	if selesai.Status != model.OrderStatusSelesai {
		t.Errorf("status = %q, want selesai", selesai.Status)
	}
}

func TestUpdateItemStatusValidasi(t *testing.T) {
	svc := newTestPOS()
	ctx := context.Background()

	if _, err := svc.UpdateItemStatus(ctx, 999, model.OrderItemStatusDiproses); !errors.Is(err, ErrItemTidakDitemukan) {
		t.Errorf("err = %v, want ErrItemTidakDitemukan", err)
	}

	if _, err := svc.KDS(ctx, "gudang"); !errors.Is(err, ErrStasiunTidakValid) {
		t.Errorf("err = %v, want ErrStasiunTidakValid", err)
	}

	_, _ = svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 20000,
		Items:    []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}}},
	}, 2)
	bar, _ := svc.KDS(ctx, model.StationBar)
	itemID := bar[0].Items[0].ID

	if _, err := svc.UpdateItemStatus(ctx, itemID, "dibakar"); !errors.Is(err, ErrStatusTidakValid) {
		t.Errorf("err = %v, want ErrStatusTidakValid", err)
	}
}

func TestListOrdersAktifDanRiwayat(t *testing.T) {
	mem := memory.NewStore()
	svc := NewPOSService(mem)
	ctx := context.Background()

	pertama, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items:    []CreateOrderItemInput{{MenuItemID: 1, Qty: 2, OptionIDs: []int64{3, 6}}},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder pertama = %v", err)
	}
	kedua, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodQRIS,
		Diterima: 18000,
		Items:    []CreateOrderItemInput{{MenuItemID: 7, Qty: 1}},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder kedua = %v", err)
	}

	rec, err := mem.FindOrder(ctx, pertama.OrderID)
	if err != nil || rec == nil {
		t.Fatalf("FindOrder = %v, %v", rec, err)
	}
	for _, line := range rec.Lines {
		if _, err := svc.UpdateItemStatus(ctx, line.Item.ID, model.OrderItemStatusSiap); err != nil {
			t.Fatalf("UpdateItemStatus = %v", err)
		}
	}
	if _, err := svc.FinishOrder(ctx, pertama.OrderID); err != nil {
		t.Fatalf("FinishOrder = %v", err)
	}

	now := time.Now().In(wib)
	dibatalkan := &model.OrderRecord{
		Order: &model.Order{
			Tanggal:    now,
			NomorUrut:  99,
			NomorLabel: "KSR-099",
			Status:     model.OrderStatusDibatalkan,
			Total:      20000,
			DibuatPada: now,
		},
		Lines: []model.OrderLine{{
			Item: &model.OrderItem{NamaSnapshot: "Menu batal", HargaSnapshot: 20000, Qty: 1, Status: model.OrderItemStatusSiap},
		}},
	}
	if err := mem.SaveOrder(ctx, dibatalkan); err != nil {
		t.Fatalf("SaveOrder dibatalkan = %v", err)
	}

	aktif, err := svc.ListOrders(ctx, OrderScopeActive, "")
	if err != nil {
		t.Fatalf("ListOrders aktif = %v", err)
	}
	if len(aktif.Orders) != 1 || aktif.Orders[0].OrderID != kedua.OrderID {
		t.Fatalf("pesanan aktif = %+v, want hanya order kedua", aktif.Orders)
	}
	if aktif.Ringkasan != nil {
		t.Errorf("ringkasan aktif = %+v, want nil", aktif.Ringkasan)
	}

	riwayat, err := svc.ListOrders(ctx, OrderScopeHistory, tanggalKey(now))
	if err != nil {
		t.Fatalf("ListOrders riwayat = %v", err)
	}
	if len(riwayat.Orders) != 3 {
		t.Fatalf("jumlah riwayat = %d, want 3", len(riwayat.Orders))
	}
	if riwayat.Ringkasan == nil {
		t.Fatal("ringkasan riwayat nil")
	}
	ringkasan := riwayat.Ringkasan
	if ringkasan.JumlahPesanan != 3 || ringkasan.Dibatalkan != 1 {
		t.Errorf("ringkasan = %+v, want 3 pesanan dan 1 dibatalkan", ringkasan)
	}
	if want := pertama.Total + kedua.Total; ringkasan.Total != want {
		t.Errorf("total = %d, want %d", ringkasan.Total, want)
	}
	if ringkasan.Tunai != pertama.Total || ringkasan.QRIS != kedua.Total {
		t.Errorf("tunai/qris = %d/%d, want %d/%d", ringkasan.Tunai, ringkasan.QRIS, pertama.Total, kedua.Total)
	}

	for _, order := range riwayat.Orders {
		if order.OrderID != pertama.OrderID {
			continue
		}
		if len(order.Items) != 1 || order.Items[0].Qty != 2 || len(order.Items[0].Opsi) != 2 {
			t.Errorf("item riwayat = %+v, want qty 2 dengan 2 opsi", order.Items)
		}
	}
}

func TestListOrdersValidasi(t *testing.T) {
	svc := newTestPOS()
	ctx := context.Background()

	if _, err := svc.ListOrders(ctx, "semua", ""); !errors.Is(err, ErrScopeTidakValid) {
		t.Errorf("scope err = %v, want ErrScopeTidakValid", err)
	}
	if _, err := svc.ListOrders(ctx, OrderScopeHistory, "2026-02-31"); !errors.Is(err, ErrTanggalTidakValid) {
		t.Errorf("tanggal err = %v, want ErrTanggalTidakValid", err)
	}
}

func TestRefundOrderBerhasil(t *testing.T) {
	mem := memory.NewStore()
	svc := NewPOSService(mem)
	ctx := context.Background()

	created, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items:    []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}}},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}

	aktif, err := svc.ListOrders(ctx, OrderScopeActive, "")
	if err != nil {
		t.Fatalf("ListOrders = %v", err)
	}
	if len(aktif.Orders) != 1 || !aktif.Orders[0].BisaRefund {
		t.Fatalf("pesanan aktif = %+v, want 1 pesanan bisa refund", aktif.Orders)
	}

	view, err := svc.RefundOrder(ctx, created.OrderID, "  salah pesan  ", 2)
	if err != nil {
		t.Fatalf("RefundOrder = %v", err)
	}
	if view.Status != model.OrderStatusDibatalkan {
		t.Errorf("status = %q, want dibatalkan", view.Status)
	}
	if view.BisaRefund {
		t.Errorf("bisa_refund = true setelah refund")
	}

	rec, err := mem.FindOrder(ctx, created.OrderID)
	if err != nil || rec == nil {
		t.Fatalf("FindOrder = %v, %v", rec, err)
	}
	if rec.Order.Status != model.OrderStatusDibatalkan {
		t.Errorf("order status = %q, want dibatalkan", rec.Order.Status)
	}
	if rec.Payment == nil || rec.Payment.Status != model.PaymentStatusRefund {
		t.Errorf("payment = %+v, want refund", rec.Payment)
	}
	var lastLog *model.OrderStatusLog
	if len(rec.Logs) > 0 {
		lastLog = rec.Logs[len(rec.Logs)-1]
	}
	if lastLog == nil || lastLog.KeStatus != model.OrderStatusDibatalkan || lastLog.Alasan != "salah pesan" {
		t.Errorf("log refund = %+v, want dibatalkan dengan alasan", lastLog)
	}
	if lastLog != nil && (lastLog.UserID == nil || *lastLog.UserID != 2) {
		t.Errorf("user log = %v, want 2", lastLog.UserID)
	}

	aktifLagi, err := svc.ListOrders(ctx, OrderScopeActive, "")
	if err != nil {
		t.Fatalf("ListOrders setelah refund = %v", err)
	}
	if len(aktifLagi.Orders) != 0 {
		t.Errorf("pesanan aktif setelah refund = %d, want 0", len(aktifLagi.Orders))
	}
}

func TestRefundOrderValidasi(t *testing.T) {
	svc := newTestPOS()
	ctx := context.Background()

	created, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items:    []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}}},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}

	if _, err := svc.RefundOrder(ctx, created.OrderID, "   ", 2); !errors.Is(err, ErrAlasanRefundTidakValid) {
		t.Errorf("alasan kosong err = %v, want ErrAlasanRefundTidakValid", err)
	}
	if _, err := svc.RefundOrder(ctx, 999, "salah", 2); !errors.Is(err, ErrOrderTidakDitemukan) {
		t.Errorf("order tidak ada err = %v, want ErrOrderTidakDitemukan", err)
	}

	bar, err := svc.KDS(ctx, model.StationBar)
	if err != nil || len(bar) != 1 {
		t.Fatalf("KDS = %+v, %v", bar, err)
	}
	itemID := bar[0].Items[0].ID
	if _, err := svc.UpdateItemStatus(ctx, itemID, model.OrderItemStatusDiproses); err != nil {
		t.Fatalf("UpdateItemStatus = %v", err)
	}

	if _, err := svc.RefundOrder(ctx, created.OrderID, "salah", 2); !errors.Is(err, ErrRefundTidakBoleh) {
		t.Errorf("sudah diproses err = %v, want ErrRefundTidakBoleh", err)
	}
}

func TestListOrdersAktifHanyaHariIni(t *testing.T) {
	mem := memory.NewStore()
	svc := NewPOSService(mem)
	ctx := context.Background()

	baru, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items:    []CreateOrderItemInput{{MenuItemID: 1, Qty: 1, OptionIDs: []int64{3}}},
	}, 2)
	if err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}

	kemarin := time.Now().In(wib).AddDate(0, 0, -1)
	lama := &model.OrderRecord{
		Order: &model.Order{
			Tanggal:    kemarin,
			NomorUrut:  50,
			NomorLabel: "KSR-050",
			Status:     model.OrderStatusSiap,
			Total:      18000,
			DibuatPada: kemarin,
		},
		Lines: []model.OrderLine{{
			Item: &model.OrderItem{NamaSnapshot: "Menu lama", HargaSnapshot: 18000, Qty: 1, Status: model.OrderItemStatusSiap},
		}},
	}
	if err := mem.SaveOrder(ctx, lama); err != nil {
		t.Fatalf("SaveOrder = %v", err)
	}

	aktif, err := svc.ListOrders(ctx, OrderScopeActive, "")
	if err != nil {
		t.Fatalf("ListOrders aktif = %v", err)
	}
	if len(aktif.Orders) != 1 || aktif.Orders[0].OrderID != baru.OrderID {
		t.Fatalf("pesanan aktif = %+v, want hanya pesanan hari ini", aktif.Orders)
	}

	kds, err := svc.KDS(ctx, model.StationBar)
	if err != nil {
		t.Fatalf("KDS = %v", err)
	}
	for _, order := range kds {
		if order.OrderID == lama.Order.ID {
			t.Errorf("pesanan kemarin tidak boleh muncul di KDS")
		}
	}
}
