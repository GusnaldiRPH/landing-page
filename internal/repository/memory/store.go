package memory

import (
	"context"
	"sync"
	"time"

	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository"
)

var wib = time.FixedZone("WIB", 7*60*60)

func tanggalKey(t time.Time) string {
	return t.In(wib).Format("2006-01-02")
}

// Store adalah penyimpanan in-memory untuk menu dan pesanan. Dipakai hanya
// saat database tidak dikonfigurasi (lokal); data hilang saat proses berhenti.
type Store struct {
	mu         sync.Mutex
	categories []model.Category
	items      []model.MenuItemDetail
	tables     []model.DiningTable
	orders     []*model.OrderRecord
	counters   map[string]int
	images     map[int64]*model.MenuImage

	nextImageVersi int64
	nextOrderID     int64
	nextItemID      int64
	nextOptionRowID int64
	nextPaymentID   int64
	nextLogID       int64
	nextCategoryID  int64
	nextMenuItemID  int64
}

// NewStore membuat store in-memory berisi menu demo.
func NewStore() *Store {
	store := &Store{counters: map[string]int{}, images: map[int64]*model.MenuImage{}}
	store.seed()
	for _, category := range store.categories {
		if category.ID > store.nextCategoryID {
			store.nextCategoryID = category.ID
		}
	}
	for _, detail := range store.items {
		if detail.Item.ID > store.nextMenuItemID {
			store.nextMenuItemID = detail.Item.ID
		}
	}
	return store
}

// Menu mengembalikan salinan data menu aktif untuk layar POS.
func (s *Store) Menu(_ context.Context) (model.MenuData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]model.MenuItemDetail, 0, len(s.items))
	for _, detail := range s.items {
		if detail.Item.Aktif {
			items = append(items, s.withImage(detail))
		}
	}
	return cloneMenu(model.MenuData{
		Categories: s.categories,
		Items:      items,
		Tables:     s.tables,
	}), nil
}

// AdminMenu mengembalikan seluruh menu termasuk yang nonaktif.
func (s *Store) AdminMenu(_ context.Context) (model.MenuData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]model.MenuItemDetail, 0, len(s.items))
	for _, detail := range s.items {
		items = append(items, s.withImage(detail))
	}
	return cloneMenu(model.MenuData{
		Categories: s.categories,
		Items:      items,
		Tables:     s.tables,
	}), nil
}

// withImage melengkapi detail menu dengan penanda foto in-memory. Pemanggil
// harus sudah memegang lock.
func (s *Store) withImage(detail model.MenuItemDetail) model.MenuItemDetail {
	if img, ok := s.images[detail.Item.ID]; ok {
		detail.Item.GambarAda = true
		detail.Item.GambarVersi = img.DiubahPada
	} else {
		detail.Item.GambarAda = false
		detail.Item.GambarVersi = 0
	}
	return detail
}

// MenuImage mengambil foto menu in-memory. Mengembalikan (nil, nil) bila tidak ada.
func (s *Store) MenuImage(_ context.Context, menuItemID int64) (*model.MenuImage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	img, ok := s.images[menuItemID]
	if !ok {
		return nil, nil
	}
	out := *img
	out.Data = append([]byte(nil), img.Data...)
	return &out, nil
}

// SaveMenuImage menyimpan atau mengganti foto menu in-memory.
func (s *Store) SaveMenuImage(_ context.Context, menuItemID int64, mime string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextImageVersi++
	s.images[menuItemID] = &model.MenuImage{
		MenuItemID: menuItemID,
		Mime:       mime,
		Data:       append([]byte(nil), data...),
		DiubahPada: s.nextImageVersi,
	}
	return nil
}

// DeleteMenuImage menghapus foto menu in-memory.
func (s *Store) DeleteMenuImage(_ context.Context, menuItemID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.images, menuItemID)
	return nil
}

// CreateCategory menambahkan kategori baru.
func (s *Store) CreateCategory(_ context.Context, nama string, urutan int) (model.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, category := range s.categories {
		if category.Nama == nama {
			return model.Category{}, repository.ErrDuplicate
		}
	}
	s.nextCategoryID++
	category := model.Category{ID: s.nextCategoryID, Nama: nama, Urutan: urutan}
	s.categories = append(s.categories, category)
	return category, nil
}

// UpdateCategory mengubah kategori.
func (s *Store) UpdateCategory(_ context.Context, id int64, nama string, urutan int) (model.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, category := range s.categories {
		if category.ID != id {
			continue
		}
		for _, other := range s.categories {
			if other.ID != id && other.Nama == nama {
				return model.Category{}, repository.ErrDuplicate
			}
		}
		s.categories[i].Nama = nama
		s.categories[i].Urutan = urutan
		return s.categories[i], nil
	}
	return model.Category{}, repository.ErrNotFound
}

// DeleteCategory menghapus kategori yang belum dipakai menu.
func (s *Store) DeleteCategory(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	index := -1
	for i, category := range s.categories {
		if category.ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return repository.ErrNotFound
	}
	for _, detail := range s.items {
		if detail.Item.CategoryID == id {
			return repository.ErrInUse
		}
	}
	s.categories = append(s.categories[:index], s.categories[index+1:]...)
	return nil
}

// CreateMenuItem menyimpan menu baru tanpa grup opsi.
func (s *Store) CreateMenuItem(_ context.Context, item model.MenuItem) (model.MenuItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextMenuItemID++
	item.ID = s.nextMenuItemID
	s.items = append(s.items, model.MenuItemDetail{Item: item, Groups: []model.OptionGroupDetail{}})
	return s.withImage(model.MenuItemDetail{Item: item}).Item, nil
}

// UpdateMenuItem mengubah data menu dan mempertahankan grup opsinya.
func (s *Store) UpdateMenuItem(_ context.Context, item model.MenuItem) (model.MenuItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.items {
		if s.items[i].Item.ID != item.ID {
			continue
		}
		s.items[i].Item = item
		return s.withImage(s.items[i]).Item, nil
	}
	return model.MenuItem{}, repository.ErrNotFound
}

// SetMenuItemStatus mengubah status tersedia dan/atau aktif menu.
func (s *Store) SetMenuItemStatus(_ context.Context, id int64, tersedia, aktif *bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.items {
		if s.items[i].Item.ID != id {
			continue
		}
		if tersedia != nil {
			s.items[i].Item.Tersedia = *tersedia
		}
		if aktif != nil {
			s.items[i].Item.Aktif = *aktif
		}
		return nil
	}
	return repository.ErrNotFound
}

// OrdersBetween mengembalikan pesanan pada rentang tanggal (YYYY-MM-DD, WIB).
func (s *Store) OrdersBetween(_ context.Context, from, to string) ([]*model.OrderRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]*model.OrderRecord, 0)
	for _, rec := range s.orders {
		key := tanggalKey(rec.Order.Tanggal)
		if key >= from && key <= to {
			out = append(out, cloneOrder(rec))
		}
	}
	return out, nil
}

// PeekNomor mengembalikan nomor urut berikutnya tanpa menaikkan counter.
func (s *Store) PeekNomor(_ context.Context, tanggal string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counters[tanggal] + 1, nil
}

// NextNomor menaikkan dan mengembalikan nomor urut untuk tanggal tertentu.
func (s *Store) NextNomor(_ context.Context, tanggal string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counters[tanggal]++
	return s.counters[tanggal], nil
}

// SaveOrder menyimpan pesanan dan mengisi id yang belum ada.
func (s *Store) SaveOrder(_ context.Context, rec *model.OrderRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextOrderID++
	rec.Order.ID = s.nextOrderID

	for i := range rec.Lines {
		s.nextItemID++
		rec.Lines[i].Item.ID = s.nextItemID
		rec.Lines[i].Item.OrderID = rec.Order.ID
		for _, option := range rec.Lines[i].Options {
			s.nextOptionRowID++
			option.ID = s.nextOptionRowID
			option.OrderItemID = rec.Lines[i].Item.ID
		}
	}

	if rec.Payment != nil {
		s.nextPaymentID++
		rec.Payment.ID = s.nextPaymentID
		rec.Payment.OrderID = rec.Order.ID
	}

	for i := range rec.Logs {
		if rec.Logs[i] == nil {
			continue
		}
		s.nextLogID++
		rec.Logs[i].ID = s.nextLogID
		rec.Logs[i].OrderID = rec.Order.ID
	}

	s.orders = append(s.orders, cloneOrder(rec))
	return nil
}

// ActiveOrders mengembalikan pesanan yang belum selesai atau dibatalkan.
func (s *Store) ActiveOrders(_ context.Context) ([]*model.OrderRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*model.OrderRecord, 0)
	for _, rec := range s.orders {
		if rec.Order.Status == model.OrderStatusSelesai || rec.Order.Status == model.OrderStatusDibatalkan {
			continue
		}
		out = append(out, cloneOrder(rec))
	}
	return out, nil
}

// OrdersByDate mengembalikan pesanan pada tanggal (YYYY-MM-DD, WIB).
func (s *Store) OrdersByDate(_ context.Context, tanggal string) ([]*model.OrderRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*model.OrderRecord, 0)
	for _, rec := range s.orders {
		if tanggalKey(rec.Order.Tanggal) == tanggal {
			out = append(out, cloneOrder(rec))
		}
	}
	return out, nil
}

// FindOrder mengambil satu pesanan. Mengembalikan (nil, nil) bila tidak ada.
func (s *Store) FindOrder(_ context.Context, orderID int64) (*model.OrderRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rec := range s.orders {
		if rec.Order.ID == orderID {
			return cloneOrder(rec), nil
		}
	}
	return nil, nil
}

// UpdateItemStatus mengubah status satu item pesanan.
func (s *Store) UpdateItemStatus(_ context.Context, itemID int64, status string, at time.Time) (*model.OrderRecord, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, rec := range s.orders {
		for _, line := range rec.Lines {
			if line.Item.ID != itemID {
				continue
			}
			line.Item.Status = status
			if status == model.OrderItemStatusDiproses && line.Item.MulaiPada == nil {
				mulai := at
				line.Item.MulaiPada = &mulai
			}
			if status == model.OrderItemStatusSiap {
				siap := at
				line.Item.SiapPada = &siap
			}
			return cloneOrder(rec), true, nil
		}
	}
	return nil, false, nil
}

// UpdateOrderStatus mengubah status pesanan.
func (s *Store) UpdateOrderStatus(_ context.Context, orderID int64, status string, at time.Time) (*model.OrderRecord, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, rec := range s.orders {
		if rec.Order.ID != orderID {
			continue
		}
		rec.Order.Status = status
		switch status {
		case model.OrderStatusSiap:
			siap := at
			rec.Order.SiapPada = &siap
		case model.OrderStatusSelesai:
			selesai := at
			rec.Order.SelesaiPada = &selesai
		}
		return cloneOrder(rec), true, nil
	}
	return nil, false, nil
}

// RefundOrder membatalkan pesanan yang sudah dibayar dan menandai pembayarannya
// sebagai refund, hanya jika pesanan belum diproses KDS.
func (s *Store) RefundOrder(_ context.Context, orderID int64, alasan string, userID int64, at time.Time) (*model.OrderRecord, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, rec := range s.orders {
		if rec.Order.ID != orderID {
			continue
		}
		if rec.Order.Status != model.OrderStatusDibayar {
			return nil, false, nil
		}
		if rec.Payment == nil || rec.Payment.Status != model.PaymentStatusLunas {
			return nil, false, nil
		}
		if len(rec.Lines) == 0 {
			return nil, false, nil
		}
		for _, line := range rec.Lines {
			if line.Item == nil {
				continue
			}
			if line.Item.Status != model.OrderItemStatusAntri || line.Item.MulaiPada != nil || line.Item.SiapPada != nil {
				return nil, false, nil
			}
		}

		prev := rec.Order.Status
		rec.Order.Status = model.OrderStatusDibatalkan
		rec.Payment.Status = model.PaymentStatusRefund

		s.nextLogID++
		actor := userID
		rec.Logs = append(rec.Logs, &model.OrderStatusLog{
			ID:         s.nextLogID,
			OrderID:    orderID,
			DariStatus: &prev,
			KeStatus:   model.OrderStatusDibatalkan,
			UserID:     &actor,
			Alasan:     alasan,
			Waktu:      at,
		})
		return cloneOrder(rec), true, nil
	}
	return nil, false, nil
}

// ItemStation mengembalikan stasiun penyiapan sebuah item pesanan.
func (s *Store) ItemStation(_ context.Context, itemID int64) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, rec := range s.orders {
		for _, line := range rec.Lines {
			if line.Item.ID == itemID {
				return line.Item.Station, true, nil
			}
		}
	}
	return "", false, nil
}

func (s *Store) seed() {
	s.categories = []model.Category{
		{ID: 1, Nama: "Kopi", Urutan: 1},
		{ID: 2, Nama: "Non-Kopi", Urutan: 2},
		{ID: 3, Nama: "Camilan", Urutan: 3},
	}

	s.tables = []model.DiningTable{
		{ID: 1, Nomor: "01", Kapasitas: 2},
		{ID: 2, Nomor: "02", Kapasitas: 4},
		{ID: 3, Nomor: "03", Kapasitas: 4},
		{ID: 4, Nomor: "04", Kapasitas: 6},
	}

	gula := model.OptionGroupDetail{
		Group: model.OptionGroup{ID: 1, Nama: "Gula", Wajib: true, MaksPilih: 1},
		Options: []model.Option{
			{ID: 1, GroupID: 1, Nama: "Tanpa Gula"},
			{ID: 2, GroupID: 1, Nama: "Kurang Manis"},
			{ID: 3, GroupID: 1, Nama: "Normal"},
			{ID: 4, GroupID: 1, Nama: "Manis"},
		},
	}
	susu := model.OptionGroupDetail{
		Group: model.OptionGroup{ID: 2, Nama: "Susu", Wajib: false, MaksPilih: 1},
		Options: []model.Option{
			{ID: 5, GroupID: 2, Nama: "Susu Segar"},
			{ID: 6, GroupID: 2, Nama: "Susu Oat", TambahanHarga: 5000},
			{ID: 7, GroupID: 2, Nama: "Susu Almond", TambahanHarga: 5000},
			{ID: 8, GroupID: 2, Nama: "Tanpa Susu"},
		},
	}

	s.items = []model.MenuItemDetail{
		{
			Item:   model.MenuItem{ID: 1, CategoryID: 1, Nama: "Kopi Susu Aren", Deskripsi: "Espresso, susu, gula aren", Harga: 18000, Station: model.StationBar, Tersedia: true, Aktif: true, GambarURL: "/static/img/MenuItem/kopi-susu-aren.png"},
			Groups: []model.OptionGroupDetail{gula, susu},
		},
		{
			Item:   model.MenuItem{ID: 2, CategoryID: 1, Nama: "Americano", Deskripsi: "Espresso, air mineral", Harga: 22000, Station: model.StationBar, Tersedia: true, Aktif: true, GambarURL: "/static/img/MenuItem/americano.png"},
			Groups: []model.OptionGroupDetail{gula, susu},
		},
		{
			Item:   model.MenuItem{ID: 3, CategoryID: 1, Nama: "Pandan Latte", Deskripsi: "Espresso, susu, pandan", Harga: 25000, Station: model.StationBar, Tersedia: true, Aktif: true, GambarURL: "/static/img/MenuItem/pandan-latte.png"},
			Groups: []model.OptionGroupDetail{gula, susu},
		},
		{
			Item:   model.MenuItem{ID: 4, CategoryID: 1, Nama: "Kopi Kelapa", Deskripsi: "Espresso, kelapa muda", Harga: 29000, Station: model.StationBar, Tersedia: true, Aktif: true, GambarURL: "/static/img/MenuItem/kopi-kelapa.png"},
			Groups: []model.OptionGroupDetail{gula, susu},
		},
		{
			Item:   model.MenuItem{ID: 5, CategoryID: 2, Nama: "Matcha Susu", Deskripsi: "Matcha, susu segar", Harga: 32000, Station: model.StationBar, Tersedia: true, Aktif: true, GambarURL: "/static/img/MenuItem/matcha-susu.png"},
			Groups: []model.OptionGroupDetail{susu},
		},
		{
			Item:   model.MenuItem{ID: 6, CategoryID: 2, Nama: "Cokelat Dingin", Deskripsi: "Cokelat, susu segar", Harga: 29000, Station: model.StationBar, Tersedia: true, Aktif: true, GambarURL: "/static/img/MenuItem/cokelat-dingin.png"},
			Groups: []model.OptionGroupDetail{susu},
		},
		{
			Item: model.MenuItem{ID: 7, CategoryID: 3, Nama: "Roti Bakar Srikaya", Deskripsi: "Roti, srikaya, mentega", Harga: 30000, Station: model.StationDapur, Tersedia: true, Aktif: true, GambarURL: "/static/img/MenuItem/roti-bakar-srikaya.png"},
		},
		{
			Item: model.MenuItem{ID: 8, CategoryID: 3, Nama: "Pisang Kayu Manis", Deskripsi: "Pisang, kayu manis", Harga: 20000, Station: model.StationDapur, Tersedia: true, Aktif: true, GambarURL: "/static/img/MenuItem/pisang-kayu-manis.png"},
		},
	}
}

func cloneMenu(in model.MenuData) model.MenuData {
	out := model.MenuData{
		Categories: append([]model.Category(nil), in.Categories...),
		Tables:     append([]model.DiningTable(nil), in.Tables...),
		Items:      make([]model.MenuItemDetail, len(in.Items)),
	}
	for i, item := range in.Items {
		cloned := model.MenuItemDetail{
			Item:   item.Item,
			Groups: make([]model.OptionGroupDetail, len(item.Groups)),
		}
		for j, group := range item.Groups {
			cloned.Groups[j] = model.OptionGroupDetail{
				Group:   group.Group,
				Options: append([]model.Option(nil), group.Options...),
			}
		}
		out.Items[i] = cloned
	}
	return out
}

func cloneOrder(in *model.OrderRecord) *model.OrderRecord {
	if in == nil {
		return nil
	}

	out := &model.OrderRecord{}

	if in.Order != nil {
		order := *in.Order
		out.Order = &order
	}

	out.Lines = make([]model.OrderLine, len(in.Lines))
	for i, line := range in.Lines {
		cloned := model.OrderLine{Options: make([]*model.OrderItemOption, len(line.Options))}
		if line.Item != nil {
			item := *line.Item
			cloned.Item = &item
		}
		for j, option := range line.Options {
			if option != nil {
				op := *option
				cloned.Options[j] = &op
			}
		}
		out.Lines[i] = cloned
	}

	if in.Payment != nil {
		payment := *in.Payment
		out.Payment = &payment
	}

	out.Logs = make([]*model.OrderStatusLog, len(in.Logs))
	for i, entry := range in.Logs {
		if entry != nil {
			log := *entry
			out.Logs[i] = &log
		}
	}

	return out
}
