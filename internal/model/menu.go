package model

// Stasiun penyiapan menu sesuai CHECK constraint pada tabel menu_items/order_items.
const (
	StationBar   = "bar"
	StationDapur = "dapur"
)

// Category mewakili kategori menu.
type Category struct {
	ID     int64
	Nama   string
	Urutan int
}

// MenuItem mewakili satu menu beserta stasiun penyiapannya.
type MenuItem struct {
	ID         int64
	CategoryID int64
	Nama       string
	Deskripsi  string
	Harga      int64
	Station    string
	Tersedia   bool
	Aktif      bool
	GambarURL  string
}

// OptionGroup mengelompokkan pilihan tambahan untuk sebuah menu.
type OptionGroup struct {
	ID        int64
	Nama      string
	Wajib     bool
	MaksPilih int
}

// Option adalah satu pilihan di dalam grup opsi.
type Option struct {
	ID            int64
	GroupID       int64
	Nama          string
	TambahanHarga int64
}

// MenuItemOptionGroup menghubungkan menu dengan grup opsi yang tersedia.
type MenuItemOptionGroup struct {
	MenuItemID    int64
	OptionGroupID int64
}

// DiningTable mewakili meja makan di kedai.
type DiningTable struct {
	ID        int64
	Nomor     string
	Kapasitas int
}
