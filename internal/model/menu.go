package model

import "fmt"

// Stasiun penyiapan menu sesuai CHECK constraint pada tabel menu_items/order_items.
const (
	StationBar   = "bar"
	StationDapur = "dapur"
)

// Category mewakili kategori menu.
type Category struct {
	ID     int64  `json:"id"`
	Nama   string `json:"nama"`
	Urutan int    `json:"urutan"`
}

// MenuItem mewakili satu menu beserta stasiun penyiapannya.
type MenuItem struct {
	ID         int64  `json:"id"`
	CategoryID int64  `json:"kategori_id"`
	Nama       string `json:"nama"`
	Deskripsi  string `json:"deskripsi"`
	Harga      int64  `json:"harga"`
	Station    string `json:"station"`
	Tersedia   bool   `json:"tersedia"`
	Aktif      bool   `json:"aktif"`
	GambarURL  string `json:"gambar"`

	// GambarAda menandakan menu memiliki foto di tabel menu_images.
	// GambarVersi berubah setiap kali foto diganti, dipakai sebagai query
	// cache-busting pada URL gambar.
	GambarAda   bool  `json:"gambar_db"`
	GambarVersi int64 `json:"-"`
}

// GambarSrc mengembalikan URL gambar yang dipakai klien. Foto dari database
// diutamakan; bila belum ada, jatuh ke GambarURL lama (mis. seed statis).
func (m MenuItem) GambarSrc() string {
	if m.GambarAda {
		return fmt.Sprintf("/media/menu/%d?v=%d", m.ID, m.GambarVersi)
	}
	return m.GambarURL
}

// MenuImage adalah foto menu yang disimpan sebagai byte di database.
type MenuImage struct {
	MenuItemID int64
	Mime       string
	Data       []byte
	DiubahPada int64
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
