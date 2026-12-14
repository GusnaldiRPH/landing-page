package model

import "time"

// Metode dan status pembayaran sesuai CHECK constraint pada tabel payments.
const (
	PaymentMethodTunai    = "tunai"
	PaymentMethodQRIS     = "qris"
	PaymentMethodEWallet  = "ewallet"
	PaymentMethodTransfer = "transfer"

	PaymentStatusMenunggu = "menunggu"
	PaymentStatusLunas    = "lunas"
	PaymentStatusGagal    = "gagal"
	PaymentStatusRefund   = "refund"
)

// Payment mewakili transaksi pembayaran untuk sebuah pesanan.
type Payment struct {
	ID          int64
	OrderID     int64
	Metode      string
	Jumlah      int64
	Diterima    int64
	Kembalian   int64
	Status      string
	Referensi   string
	DibayarPada *time.Time
}
