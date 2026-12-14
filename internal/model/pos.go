package model

// OptionGroupDetail adalah satu grup opsi beserta pilihan yang tersedia.
type OptionGroupDetail struct {
	Group   OptionGroup
	Options []Option
}

// MenuItemDetail adalah satu menu beserta grup opsi yang berlaku untuk menu itu.
type MenuItemDetail struct {
	Item   MenuItem
	Groups []OptionGroupDetail
}

// MenuData adalah kumpulan data menu untuk layar kasir.
type MenuData struct {
	Categories []Category
	Items      []MenuItemDetail
	Tables     []DiningTable
}

// OrderLine menggabungkan satu item pesanan dengan opsi yang dipilih.
type OrderLine struct {
	Item    *OrderItem
	Options []*OrderItemOption
}

// OrderRecord menggabungkan pesanan dengan baris item, pembayaran, dan log status.
type OrderRecord struct {
	Order   *Order
	Lines   []OrderLine
	Payment *Payment
	Logs    []*OrderStatusLog
}

// TotalOpsi menghitung tambahan harga dari seluruh opsi pada satu baris.
func (l OrderLine) TotalOpsi() int64 {
	var total int64
	for _, option := range l.Options {
		total += option.TambahanSnapshot
	}
	return total
}

// HargaSatuan menghitung harga satu unit item termasuk tambahan opsi.
func (l OrderLine) HargaSatuan() int64 {
	if l.Item == nil {
		return 0
	}
	return l.Item.HargaSnapshot + l.TotalOpsi()
}
