package service

import (
	"context"
	"errors"
	"testing"

	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository"
	"landing-page-pkl/internal/repository/memory"
)

func newTestAdmin() (*AdminService, *memory.Store) {
	store := memory.NewStore()
	return NewAdminService(store, repository.NewDemoUserRepository()), store
}

func boolPtr(v bool) *bool {
	return &v
}

func TestAdminCreateCategoryDuplikat(t *testing.T) {
	svc, _ := newTestAdmin()
	ctx := context.Background()

	if _, err := svc.CreateCategory(ctx, CategoryInput{Nama: "Kopi", Urutan: 1}); !errors.Is(err, ErrAdminDuplikat) {
		t.Fatalf("CreateCategory duplikat = %v, want ErrAdminDuplikat", err)
	}
}

func TestAdminMenuValidation(t *testing.T) {
	svc, _ := newTestAdmin()
	ctx := context.Background()

	cases := []MenuItemInput{
		{Nama: "", CategoryID: 1, Harga: 1000, Station: model.StationBar},
		{Nama: "Menu", CategoryID: 1, Harga: -1, Station: model.StationBar},
		{Nama: "Menu", CategoryID: 1, Harga: 1000, Station: "gudang"},
		{Nama: "Menu", CategoryID: 999, Harga: 1000, Station: model.StationBar},
	}
	for _, input := range cases {
		if _, err := svc.CreateMenu(ctx, input); !errors.Is(err, ErrAdminValidasi) {
			t.Errorf("CreateMenu(%+v) = %v, want ErrAdminValidasi", input, err)
		}
	}

	menu, err := svc.Menu(ctx)
	if err != nil {
		t.Fatalf("Menu = %v", err)
	}
	created, err := svc.CreateMenu(ctx, MenuItemInput{
		Nama:       "Menu Baru",
		CategoryID: menu.Categories[0].ID,
		Harga:      15000,
		Station:    model.StationBar,
	})
	if err != nil {
		t.Fatalf("CreateMenu valid = %v", err)
	}
	if !created.Tersedia || !created.Aktif {
		t.Errorf("menu baru = %+v, want tersedia dan aktif", created)
	}
}

func TestAdminDeleteCategoryTerpakai(t *testing.T) {
	svc, _ := newTestAdmin()
	ctx := context.Background()

	if err := svc.DeleteCategory(ctx, 1); !errors.Is(err, ErrAdminKategoriDipakai) {
		t.Fatalf("DeleteCategory = %v, want ErrAdminKategoriDipakai", err)
	}
}

func TestAdminStaffProtection(t *testing.T) {
	svc, _ := newTestAdmin()
	ctx := context.Background()

	if _, err := svc.UpdateStaff(ctx, 1, StaffInput{
		Nama: "Admin Kedai", Username: "admin", Role: model.RoleKasir, Aktif: boolPtr(true),
	}, 1); !errors.Is(err, ErrAdminDiriSendiri) {
		t.Fatalf("ubah peran sendiri = %v, want ErrAdminDiriSendiri", err)
	}

	if _, err := svc.UpdateStaff(ctx, 1, StaffInput{
		Nama: "Admin Kedai", Username: "admin", Role: model.RoleKasir, Aktif: boolPtr(true),
	}, 2); !errors.Is(err, ErrAdminAdminTerakhir) {
		t.Fatalf("nonaktifkan admin terakhir = %v, want ErrAdminAdminTerakhir", err)
	}

	if _, err := svc.CreateStaff(ctx, StaffInput{
		Nama: "Duplikat", Username: "naya", Role: model.RoleKasir, PIN: "123456",
	}); !errors.Is(err, ErrAdminDuplikat) {
		t.Fatalf("username duplikat = %v, want ErrAdminDuplikat", err)
	}

	if err := svc.ResetPIN(ctx, 2, "12"); !errors.Is(err, ErrAdminValidasi) {
		t.Fatalf("PIN pendek = %v, want ErrAdminValidasi", err)
	}

	user, err := svc.CreateStaff(ctx, StaffInput{
		Nama: "Kasir Baru", Username: "kasir.baru", Role: model.RoleKasir, PIN: "123456",
	})
	if err != nil {
		t.Fatalf("CreateStaff = %v", err)
	}
	if !user.Aktif || user.PinHash == "" || user.PinHash == "123456" {
		t.Errorf("staf baru = %+v, want aktif dan PIN ter-hash", user)
	}
}

func TestAdminReport(t *testing.T) {
	svc, store := newTestAdmin()
	ctx := context.Background()
	pos := NewPOSService(store)

	if _, err := pos.CreateOrder(ctx, CreateOrderInput{
		Metode:   model.PaymentMethodTunai,
		Diterima: 50000,
		Items:    []CreateOrderItemInput{{MenuItemID: 1, Qty: 2, OptionIDs: []int64{3, 6}}},
	}, 2); err != nil {
		t.Fatalf("CreateOrder = %v", err)
	}

	report, err := svc.Report(ctx, "", "")
	if err != nil {
		t.Fatalf("Report = %v", err)
	}
	if report.TotalPenjualan != 46000 || report.JumlahPesanan != 1 {
		t.Errorf("laporan = %+v, want total 46000 dan 1 pesanan", report)
	}
	if len(report.PerHari) != 1 || report.PerHari[0].Total != 46000 {
		t.Errorf("per hari = %+v, want satu hari total 46000", report.PerHari)
	}
	if len(report.PerMetode) != 1 || report.PerMetode[0].Metode != model.PaymentMethodTunai {
		t.Errorf("per metode = %+v, want tunai", report.PerMetode)
	}

	if _, err := svc.Report(ctx, "2026-02-10", "2026-02-01"); !errors.Is(err, ErrAdminRentang) {
		t.Errorf("rentang terbalik = %v, want ErrAdminRentang", err)
	}
	if _, err := svc.Report(ctx, "2024-01-01", "2026-02-01"); !errors.Is(err, ErrAdminRentang) {
		t.Errorf("rentang terlalu panjang = %v, want ErrAdminRentang", err)
	}
	if _, err := svc.SummaryForDate(ctx, "2026-02-31"); !errors.Is(err, ErrAdminValidasi) {
		t.Errorf("tanggal tidak valid = %v, want ErrAdminValidasi", err)
	}
}
