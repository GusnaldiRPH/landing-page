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
