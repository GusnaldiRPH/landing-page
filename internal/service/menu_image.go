package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"

	"landing-page-pkl/internal/model"
)

// Kesalahan unggah foto menu.
var (
	ErrGambarKosong       = errors.New("berkas gambar kosong")
	ErrGambarTerlaluBesar = errors.New("gambar maksimal 2 MB")
	ErrGambarFormat       = errors.New("format gambar harus JPEG, PNG, atau WebP")
)

// MaxGambarBytes adalah batas keras ukuran foto menu setelah kompresi browser.
const MaxGambarBytes = 2 << 20

// allowedGambar adalah tipe MIME yang diterima untuk foto menu.
var allowedGambar = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// validasiGambar memeriksa ukuran dan tipe isi berkas. Tipe dideteksi dari
// byte awal, bukan dari nama berkas atau header klien.
func validasiGambar(data []byte) (string, error) {
	if len(data) == 0 {
		return "", ErrGambarKosong
	}
	if len(data) > MaxGambarBytes {
		return "", ErrGambarTerlaluBesar
	}
	mime := http.DetectContentType(data)
	if !allowedGambar[mime] {
		return "", ErrGambarFormat
	}
	// Pastikan header gambar benar-benar dapat di-decode agar berkas rusak
	// tidak tersimpan.
	if mime == "image/jpeg" || mime == "image/png" {
		if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
			return "", fmt.Errorf("%w: %v", ErrGambarFormat, err)
		}
	}
	return mime, nil
}

// MenuImage mengambil foto menu untuk disajikan lewat /media/menu/:id.
func (s *POSService) MenuImage(ctx context.Context, menuItemID int64) (*model.MenuImage, error) {
	img, err := s.store.MenuImage(ctx, menuItemID)
	if err != nil {
		return nil, storageErr(err)
	}
	return img, nil
}
