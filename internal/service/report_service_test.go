package service

import (
	"context"
	"testing"
	"time"

	"landing-page-pkl/internal/model"
)

func TestSummaryHariIni(t *testing.T) {
	svc := newTestPOS()
	ctx := context.Background()

	// 2 x Kopi Susu Aren + Susu Oat = 46.000, tunai
	if _, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items:    []CreateOrderItemInput{{MenuItemID: 1, Qty: 2, OptionIDs: []int64{3, 6}}},
	}, 2); err != nil {
		t.Fatalf("CreateOrder 1 = %v", err)
	}

	// Roti Bakar Srikaya = 30.000, QRIS
	if _, err := svc.CreateOrder(ctx, CreateOrderInput{
		Metode: model.PaymentMethodQRIS,
		Items:  []CreateOrderItemInput{{MenuItemID: 7, Qty: 1}},
	}, 2); err != nil {
		t.Fatalf("CreateOrder 2 = %v", err)
	}

	sum, err := svc.Summary(ctx, time.Now())
	if err != nil {
		t.Fatalf("Summary = %v", err)
	}

	if sum.JumlahPesanan != 2 {
		t.Errorf("JumlahPesanan = %d, want 2", sum.JumlahPesanan)
	}
	if sum.TotalPenjualan != 76000 {
		t.Errorf("TotalPenjualan = %d, want 76000", sum.TotalPenjualan)
	}
	if sum.RataRata != 38000 {
		t.Errorf("RataRata = %d, want 38000", sum.RataRata)
	}
	if sum.Antrean != 2 {
		t.Errorf("Antrean = %d, want 2", sum.Antrean)
	}
	if len(sum.PerMetode) != 2 {
		t.Fatalf("PerMetode = %d baris, want 2", len(sum.PerMetode))
	}
	if len(sum.ItemTerlaris) == 0 || sum.ItemTerlaris[0].Nama != "Kopi Susu Aren" || sum.ItemTerlaris[0].Qty != 2 {
		t.Errorf("ItemTerlaris = %+v, want Kopi Susu Aren qty 2 di urutan pertama", sum.ItemTerlaris)
	}
	if len(sum.Terbaru) != 2 {
		t.Errorf("Terbaru = %d baris, want 2", len(sum.Terbaru))
	}
}

func TestSummaryKosong(t *testing.T) {
	sum, err := newTestPOS().Summary(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("Summary = %v", err)
	}
	if sum.JumlahPesanan != 0 || sum.TotalPenjualan != 0 || sum.RataRata != 0 {
		t.Errorf("summary kosong = %+v, want semua nol", sum)
	}
}