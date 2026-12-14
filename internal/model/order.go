package model

import "time"

// Tipe pesanan dan status sesuai CHECK constraint pada tabel orders/order_items.
const (
	OrderTypeDineIn   = "dine_in"
	OrderTypeTakeAway = "take_away"

	OrderStatusMenungguPembayaran = "menunggu_pembayaran"
	OrderStatusDibayar            = "dibayar"
	OrderStatusDiproses           = "diproses"
	OrderStatusSiap               = "siap"
	OrderStatusSelesai            = "selesai"
	OrderStatusDibatalkan         = "dibatalkan"

	OrderItemStatusAntri    = "antri"
	OrderItemStatusDiproses = "diproses"
	OrderItemStatusSiap     = "siap"
)

// Order mewakili satu pesanan pelanggan.
type Order struct {
	ID            int64
	Tanggal       time.Time
	NomorUrut     int
	NomorLabel    string
	Tipe          string
	TableID       *int64
	KasirID       int64
	NamaPelanggan string
	Status        string
	Subtotal      int64
	Pajak         int64
	Diskon        int64
	Total         int64
	Catatan       string
	DibuatPada    time.Time
	DibayarPada   *time.Time
	SiapPada      *time.Time
	SelesaiPada   *time.Time
}

// OrderItem mewakili satu baris menu dalam pesanan.
type OrderItem struct {
	ID            int64
	OrderID       int64
	MenuItemID    int64
	NamaSnapshot  string
	HargaSnapshot int64
	Qty           int
	Catatan       string
	Station       string
	Status        string
	MulaiPada     *time.Time
	SiapPada      *time.Time
}

// OrderItemOption menyimpan opsi yang dipilih untuk satu item pesanan.
type OrderItemOption struct {
	ID               int64
	OrderItemID      int64
	OptionID         int64
	NamaSnapshot     string
	TambahanSnapshot int64
}

// OrderStatusLog mencatat perpindahan status pesanan.
type OrderStatusLog struct {
	ID         int64
	OrderID    int64
	DariStatus *string
	KeStatus   string
	UserID     *int64
	Alasan     string
	Waktu      time.Time
}

// DailyCounter menyimpan nomor urut terakhir untuk penomoran harian.
type DailyCounter struct {
	Tanggal  time.Time
	Terakhir int
}
