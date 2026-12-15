package service

import (
	"context"
	"sort"
	"time"

	"landing-page-pkl/internal/model"
)

// MetodeRow adalah rekap penjualan per metode pembayaran.
type MetodeRow struct {
	Metode string `json:"metode"`
	Jumlah int    `json:"jumlah"`
	Total  int64  `json:"total"`
}

// ItemTerlaris adalah rekap penjualan per menu.
type ItemTerlaris struct {
	Nama  string `json:"nama"`
	Qty   int    `json:"qty"`
	Omzet int64  `json:"omzet"`
}

// PesananTerbaru adalah satu baris pesanan pada tabel dashboard.
type PesananTerbaru struct {
	OrderID       int64     `json:"order_id"`
	NomorLabel    string    `json:"nomor_label"`
	NamaPelanggan string    `json:"nama_pelanggan"`
	Metode        string    `json:"metode"`
	Status        string    `json:"status"`
	Total         int64     `json:"total"`
	DibuatPada    time.Time `json:"dibuat_pada"`
}

// SalesSummary adalah ringkasan penjualan satu hari untuk dashboard admin.
type SalesSummary struct {
	Tanggal        string           `json:"tanggal"`
	TotalPenjualan int64            `json:"total_penjualan"`
	JumlahPesanan  int              `json:"jumlah_pesanan"`
	RataRata       int64            `json:"rata_rata"`
	Antrean        int              `json:"antrean"`
	Dibatalkan     int              `json:"dibatalkan"`
	PerMetode      []MetodeRow      `json:"per_metode"`
	PerStatus      map[string]int   `json:"per_status"`
	ItemTerlaris   []ItemTerlaris   `json:"item_terlaris"`
	Terbaru        []PesananTerbaru `json:"terbaru"`
}

const (
	maxItemTerlaris = 5
	maxPesananBaru  = 10
)

// Summary menghitung ringkasan penjualan untuk tanggal (WIB) dari waktu now.
// Pesanan dibatalkan tidak dihitung sebagai penjualan.
func (s *POSService) Summary(ctx context.Context, now time.Time) (*SalesSummary, error) {
	hari := tanggalKey(now)
	recs, err := s.store.OrdersByDate(ctx, hari)
	if err != nil {
		return nil, storageErr(err)
	}
	return summarizeOrders(hari, recs), nil
}

// summarizeOrders menghitung ringkasan satu hari dari daftar pesanan.
func summarizeOrders(hari string, recs []*model.OrderRecord) *SalesSummary {
	out := &SalesSummary{
		Tanggal:      hari,
		PerMetode:    []MetodeRow{},
		PerStatus:    map[string]int{},
		ItemTerlaris: []ItemTerlaris{},
		Terbaru:      []PesananTerbaru{},
	}

	metode := map[string]*MetodeRow{}
	items := map[string]*ItemTerlaris{}
	harian := make([]*model.OrderRecord, 0)

	for _, rec := range recs {
		if rec == nil || rec.Order == nil {
			continue
		}
		harian = append(harian, rec)
		out.PerStatus[rec.Order.Status]++

		if rec.Order.Status == model.OrderStatusDibatalkan {
			out.Dibatalkan++
			continue
		}

		out.JumlahPesanan++
		out.TotalPenjualan += rec.Order.Total
		if rec.Order.Status != model.OrderStatusSelesai {
			out.Antrean++
		}

		if rec.Payment != nil {
			row, ok := metode[rec.Payment.Metode]
			if !ok {
				row = &MetodeRow{Metode: rec.Payment.Metode}
				metode[rec.Payment.Metode] = row
			}
			row.Jumlah++
			row.Total += rec.Payment.Jumlah
		}

		for _, line := range rec.Lines {
			if line.Item == nil {
				continue
			}
			row, ok := items[line.Item.NamaSnapshot]
			if !ok {
				row = &ItemTerlaris{Nama: line.Item.NamaSnapshot}
				items[line.Item.NamaSnapshot] = row
			}
			row.Qty += line.Item.Qty
			row.Omzet += line.HargaSatuan() * int64(line.Item.Qty)
		}
	}

	if out.JumlahPesanan > 0 {
		out.RataRata = out.TotalPenjualan / int64(out.JumlahPesanan)
	}

	for _, row := range metode {
		out.PerMetode = append(out.PerMetode, *row)
	}
	sort.Slice(out.PerMetode, func(i, j int) bool {
		if out.PerMetode[i].Total == out.PerMetode[j].Total {
			return out.PerMetode[i].Metode < out.PerMetode[j].Metode
		}
		return out.PerMetode[i].Total > out.PerMetode[j].Total
	})

	for _, row := range items {
		out.ItemTerlaris = append(out.ItemTerlaris, *row)
	}
	sort.Slice(out.ItemTerlaris, func(i, j int) bool {
		if out.ItemTerlaris[i].Qty == out.ItemTerlaris[j].Qty {
			return out.ItemTerlaris[i].Nama < out.ItemTerlaris[j].Nama
		}
		return out.ItemTerlaris[i].Qty > out.ItemTerlaris[j].Qty
	})
	if len(out.ItemTerlaris) > maxItemTerlaris {
		out.ItemTerlaris = out.ItemTerlaris[:maxItemTerlaris]
	}

	sort.Slice(harian, func(i, j int) bool {
		a, b := harian[i].Order, harian[j].Order
		if a.DibuatPada.Equal(b.DibuatPada) {
			return a.ID > b.ID
		}
		return a.DibuatPada.After(b.DibuatPada)
	})
	for i, rec := range harian {
		if i >= maxPesananBaru {
			break
		}
		metodeBayar := ""
		if rec.Payment != nil {
			metodeBayar = rec.Payment.Metode
		}
		out.Terbaru = append(out.Terbaru, PesananTerbaru{
			OrderID:       rec.Order.ID,
			NomorLabel:    rec.Order.NomorLabel,
			NamaPelanggan: rec.Order.NamaPelanggan,
			Metode:        metodeBayar,
			Status:        rec.Order.Status,
			Total:         rec.Order.Total,
			DibuatPada:    rec.Order.DibuatPada,
		})
	}

	return out
}

// DailySalesRow adalah rekap penjualan satu hari pada laporan rentang tanggal.
type DailySalesRow struct {
	Tanggal       string `json:"tanggal"`
	Total         int64  `json:"total"`
	JumlahPesanan int    `json:"jumlah_pesanan"`
	Dibatalkan    int    `json:"dibatalkan"`
}

// SalesReport adalah laporan penjualan untuk rentang tanggal tertentu.
type SalesReport struct {
	Dari           string          `json:"dari"`
	Sampai         string          `json:"sampai"`
	TotalPenjualan int64           `json:"total_penjualan"`
	JumlahPesanan  int             `json:"jumlah_pesanan"`
	RataRata       int64           `json:"rata_rata"`
	Dibatalkan     int             `json:"dibatalkan"`
	PerMetode      []MetodeRow     `json:"per_metode"`
	PerStatus      map[string]int  `json:"per_status"`
	ItemTerlaris   []ItemTerlaris  `json:"item_terlaris"`
	PerHari        []DailySalesRow `json:"per_hari"`
}
