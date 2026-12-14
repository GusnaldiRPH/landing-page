package service

import (
	"strings"

	"landing-page-pkl/internal/model"
)

// hitungPembayaran memvalidasi metode bayar dan menghitung kembalian.
// Pembayaran tunai wajib menutup total; QRIS dianggap lunas sebesar total.
func hitungPembayaran(metode string, total, diterima int64) (string, int64, int64, error) {
	metode = strings.ToLower(strings.TrimSpace(metode))
	if metode == "" {
		metode = model.PaymentMethodTunai
	}

	switch metode {
	case model.PaymentMethodTunai:
		if diterima < total {
			return "", 0, 0, ErrPembayaranTidakCukup
		}
		return metode, diterima, diterima - total, nil
	case model.PaymentMethodQRIS:
		return metode, total, 0, nil
	default:
		return "", 0, 0, ErrMetodeTidakValid
	}
}
