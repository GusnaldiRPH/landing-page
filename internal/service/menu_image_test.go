package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository/memory"
)

func pngKeci1(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png = %v", err)
	}
	return buf.Bytes()
}

func TestValidasiGambar(t *testing.T) {
	valid := pngKeci1(t)

	cases := []struct {
		name string
		data []byte
		want error
	}{
		{"kosong", nil, ErrGambarKosong},
		{"bukan gambar", []byte("halo dunia"), ErrGambarFormat},
		{"terlalu besar", make([]byte, MaxGambarBytes+1), ErrGambarTerlaluBesar},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := validasiGambar(tc.data); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}

	if mime, err := validasiGambar(valid); err != nil || mime != "image/png" {
		t.Errorf("validasi png = %q, %v; want image/png nil", mime, err)
	}
}

func TestUploadMenuImage(t *testing.T) {
	store := memory.NewStore()
	svc := NewAdminService(store, nil)
	pos := NewPOSService(store)
	ctx := context.Background()
	valid := pngKeci1(t)

	if _, err := svc.UploadMenuImage(ctx, 1, valid); err != nil {
		t.Fatalf("UploadMenuImage = %v", err)
	}

	menu, err := store.AdminMenu(ctx)
	if err != nil {
		t.Fatalf("AdminMenu = %v", err)
	}
	found := false
	for _, detail := range menu.Items {
		if detail.Item.ID != 1 {
			continue
		}
		found = true
		if !detail.Item.GambarAda {
			t.Errorf("menu 1 GambarAda = false, want true")
		}
		if detail.Item.GambarSrc() == detail.Item.GambarURL {
			t.Errorf("GambarSrc masih memakai path statis: %q", detail.Item.GambarSrc())
		}
	}
	if !found {
		t.Fatal("menu 1 tidak ditemukan")
	}

	img, err := pos.MenuImage(ctx, 1)
	if err != nil || img == nil {
		t.Fatalf("MenuImage = %v, %v", img, err)
	}
	if img.Mime != "image/png" || !bytes.Equal(img.Data, valid) {
		t.Errorf("gambar tersimpan tidak sesuai")
	}

	if err := svc.DeleteMenuImage(ctx, 1); err != nil {
		t.Fatalf("DeleteMenuImage = %v", err)
	}
	if img, err := pos.MenuImage(ctx, 1); err != nil || img != nil {
		t.Errorf("setelah hapus MenuImage = %v, %v; want nil nil", img, err)
	}
}

func TestUploadMenuImageValidasi(t *testing.T) {
	svc := NewAdminService(memory.NewStore(), nil)
	ctx := context.Background()

	if _, err := svc.UploadMenuImage(ctx, 0, pngKeci1(t)); !errors.Is(err, ErrAdminTidakDitemukan) {
		t.Errorf("id 0 err = %v, want ErrAdminTidakDitemukan", err)
	}
	if _, err := svc.UploadMenuImage(ctx, 1, []byte("bukan gambar")); !errors.Is(err, ErrAdminValidasi) {
		t.Errorf("format err = %v, want ErrAdminValidasi", err)
	}
}

func TestMenuItemGambarSrcFallback(t *testing.T) {
	item := model.MenuItem{ID: 5, GambarURL: "/static/img/MenuItem/americano.png"}
	if got := item.GambarSrc(); got != item.GambarURL {
		t.Errorf("GambarSrc tanpa DB = %q, want %q", got, item.GambarURL)
	}

	item.GambarAda = true
	item.GambarVersi = 42
	if got := item.GambarSrc(); got != "/media/menu/5?v=42" {
		t.Errorf("GambarSrc dengan DB = %q", got)
	}
}
