package repository

import "errors"

// Kesalahan umum lapisan penyimpanan yang dipetakan oleh service.
var (
	// ErrDuplicate menandakan pelanggaran constraint unik.
	ErrDuplicate = errors.New("data duplikat")

	// ErrNotFound menandakan baris yang dicari tidak ada.
	ErrNotFound = errors.New("data tidak ditemukan")

	// ErrInUse menandakan baris masih direferensikan tabel lain.
	ErrInUse = errors.New("data masih dipakai")
)
