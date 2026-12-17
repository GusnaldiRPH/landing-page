package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"landing-page-pkl/internal/model"
)

// Kesalahan aturan bisnis layar kasir.
var (
	ErrKeranjangKosong      = errors.New("keranjang kosong")
	ErrJumlahTidakValid     = errors.New("jumlah item tidak valid")
	ErrMenuTidakTersedia    = errors.New("menu tidak tersedia")
	ErrOpsiWajib            = errors.New("opsi wajib belum dipilih")
	ErrOpsiTidakValid       = errors.New("opsi tidak valid")
	ErrMetodeTidakValid     = errors.New("metode pembayaran tidak valid")
	ErrPembayaranTidakCukup = errors.New("uang diterima kurang dari total")
	ErrStasiunTidakValid    = errors.New("stasiun tidak valid")
	ErrStatusTidakValid     = errors.New("status tidak valid")
	ErrItemTidakDitemukan   = errors.New("item pesanan tidak ditemukan")
	ErrOrderTidakDitemukan  = errors.New("pesanan tidak ditemukan")
	ErrScopeTidakValid      = errors.New("scope pesanan tidak valid")
	ErrTanggalTidakValid    = errors.New("tanggal tidak valid")

	ErrRefundTidakBoleh       = errors.New("pesanan tidak bisa direfund")
	ErrAlasanRefundTidakValid = errors.New("alasan refund wajib diisi (maks. 500 karakter)")

	// ErrPenyimpanan dipakai untuk kegagalan database. Detailnya hanya untuk log.
	ErrPenyimpanan = errors.New("penyimpanan data gagal")
)

// Scope daftar pesanan pada layar kasir.
const (
	OrderScopeActive  = "active"
	OrderScopeHistory = "history"
)

var wib = time.FixedZone("WIB", 7*60*60)

// POSStore adalah penyimpanan menu dan pesanan yang dibutuhkan layanan kasir.
// Diimplementasikan oleh store PostgreSQL (produksi) dan store in-memory (lokal).
type POSStore interface {
	Menu(ctx context.Context) (model.MenuData, error)
	PeekNomor(ctx context.Context, tanggal string) (int, error)
	NextNomor(ctx context.Context, tanggal string) (int, error)
	SaveOrder(ctx context.Context, rec *model.OrderRecord) error
	ActiveOrders(ctx context.Context) ([]*model.OrderRecord, error)
	OrdersByDate(ctx context.Context, tanggal string) ([]*model.OrderRecord, error)
	FindOrder(ctx context.Context, orderID int64) (*model.OrderRecord, error)
	UpdateItemStatus(ctx context.Context, itemID int64, status string, at time.Time) (*model.OrderRecord, bool, error)
	UpdateOrderStatus(ctx context.Context, orderID int64, status string, at time.Time) (*model.OrderRecord, bool, error)
	RefundOrder(ctx context.Context, orderID int64, alasan string, userID int64, at time.Time) (*model.OrderRecord, bool, error)
	ItemStation(ctx context.Context, itemID int64) (string, bool, error)
	MenuImage(ctx context.Context, menuItemID int64) (*model.MenuImage, error)
}

// POSService mengatur pembuatan pesanan, pembayaran, dan antrean KDS.
type POSService struct {
	store POSStore
}

// NewPOSService membuat layanan kasir dengan store yang diberikan.
func NewPOSService(store POSStore) *POSService {
	return &POSService{store: store}
}

func storageErr(err error) error {
	return fmt.Errorf("%w: %v", ErrPenyimpanan, err)
}

// CreateOrderItemInput adalah satu baris keranjang dari klien.
type CreateOrderItemInput struct {
	MenuItemID int64   `json:"menu_item_id"`
	Qty        int     `json:"qty"`
	Catatan    string  `json:"catatan"`
	OptionIDs  []int64 `json:"option_ids"`
}

// CreateOrderInput adalah permintaan pembuatan pesanan dari layar kasir.
type CreateOrderInput struct {
	Tipe          string                 `json:"tipe"`
	TableID       *int64                 `json:"table_id"`
	NamaPelanggan string                 `json:"nama_pelanggan"`
	Catatan       string                 `json:"catatan"`
	Metode        string                 `json:"metode"`
	Diterima      int64                  `json:"diterima"`
	Referensi     string                 `json:"referensi"`
	Items         []CreateOrderItemInput `json:"items"`
}

// CreateOrderResult adalah ringkasan pesanan yang berhasil dibuat.
type CreateOrderResult struct {
	OrderID    int64  `json:"order_id"`
	NomorUrut  int    `json:"nomor_urut"`
	NomorLabel string `json:"nomor_label"`
	Subtotal   int64  `json:"subtotal"`
	Pajak      int64  `json:"pajak"`
	Diskon     int64  `json:"diskon"`
	Total      int64  `json:"total"`
	Kembalian  int64  `json:"kembalian"`
	Metode     string `json:"metode"`
	Status     string `json:"status"`
}

// OrderItemView adalah satu item pesanan pada daftar pesanan kasir.
type OrderItemView struct {
	ID       int64    `json:"id"`
	Nama     string   `json:"nama"`
	Qty      int      `json:"qty"`
	Harga    int64    `json:"harga"`
	Subtotal int64    `json:"subtotal"`
	Catatan  string   `json:"catatan,omitempty"`
	Station  string   `json:"station"`
	Status   string   `json:"status"`
	Opsi     []string `json:"opsi"`
}

// OrderView adalah satu pesanan lengkap untuk halaman pesanan dan riwayat.
type OrderView struct {
	OrderID       int64           `json:"order_id"`
	NomorLabel    string          `json:"nomor_label"`
	Tipe          string          `json:"tipe"`
	NamaPelanggan string          `json:"nama_pelanggan"`
	Status        string          `json:"status"`
	Total         int64           `json:"total"`
	Metode        string          `json:"metode"`
	DibuatPada    time.Time       `json:"dibuat_pada"`
	SelesaiPada   *time.Time      `json:"selesai_pada,omitempty"`
	BisaRefund    bool            `json:"bisa_refund"`
	Items         []OrderItemView `json:"items"`
}

// OrderSummary adalah ringkasan pesanan satu tanggal pada halaman riwayat.
type OrderSummary struct {
	Tanggal       string `json:"tanggal"`
	JumlahPesanan int    `json:"jumlah_pesanan"`
	Total         int64  `json:"total"`
	Tunai         int64  `json:"tunai"`
	QRIS          int64  `json:"qris"`
	Dibatalkan    int    `json:"dibatalkan"`
}

// OrderList adalah respons daftar pesanan untuk layar kasir.
type OrderList struct {
	Scope     string        `json:"scope"`
	Tanggal   string        `json:"tanggal,omitempty"`
	Orders    []OrderView   `json:"orders"`
	Ringkasan *OrderSummary `json:"ringkasan,omitempty"`
}

// KDSItem adalah satu item yang harus disiapkan di stasiun.
type KDSItem struct {
	ID      int64    `json:"id"`
	Nama    string   `json:"nama"`
	Qty     int      `json:"qty"`
	Catatan string   `json:"catatan"`
	Station string   `json:"station"`
	Status  string   `json:"status"`
	Opsi    []string `json:"opsi"`
}

// KDSOrder adalah tiket pesanan untuk layar barista/koki.
type KDSOrder struct {
	OrderID       int64     `json:"order_id"`
	NomorLabel    string    `json:"nomor_label"`
	NamaPelanggan string    `json:"nama_pelanggan"`
	Tipe          string    `json:"tipe"`
	Status        string    `json:"status"`
	DibuatPada    time.Time `json:"dibuat_pada"`
	BisaRefund    bool      `json:"bisa_refund"`
	Items         []KDSItem `json:"items"`
}

// Menu mengembalikan data menu untuk kasir.
func (s *POSService) Menu(ctx context.Context) (model.MenuData, error) {
	data, err := s.store.Menu(ctx)
	if err != nil {
		return model.MenuData{}, storageErr(err)
	}
	return data, nil
}

// NextLabel mengembalikan label pesanan berikutnya untuk pratinjau.
func (s *POSService) NextLabel(ctx context.Context, now time.Time) string {
	nomor, err := s.store.PeekNomor(ctx, tanggalKey(now))
	if err != nil {
		return "KSR-???"
	}
	return labelNomor(nomor)
}

// CreateOrder membuat pesanan, mencatat pembayaran lunas, dan mengirim item ke KDS.
func (s *POSService) CreateOrder(ctx context.Context, in CreateOrderInput, kasirID int64) (*CreateOrderResult, error) {
	if len(in.Items) == 0 {
		return nil, ErrKeranjangKosong
	}

	now := time.Now().In(wib)
	menu, err := s.store.Menu(ctx)
	if err != nil {
		return nil, storageErr(err)
	}
	itemByID := make(map[int64]model.MenuItemDetail, len(menu.Items))
	for _, detail := range menu.Items {
		itemByID[detail.Item.ID] = detail
	}

	subtotal := int64(0)
	lines := make([]model.OrderLine, 0, len(in.Items))

	for _, input := range in.Items {
		if input.Qty <= 0 {
			return nil, ErrJumlahTidakValid
		}

		detail, ok := itemByID[input.MenuItemID]
		if !ok || !detail.Item.Tersedia || !detail.Item.Aktif {
			return nil, ErrMenuTidakTersedia
		}

		selected, err := pilihOpsi(detail, input.OptionIDs)
		if err != nil {
			return nil, err
		}

		line := model.OrderLine{
			Item: &model.OrderItem{
				MenuItemID:    detail.Item.ID,
				NamaSnapshot:  detail.Item.Nama,
				HargaSnapshot: detail.Item.Harga,
				Qty:           input.Qty,
				Catatan:       strings.TrimSpace(input.Catatan),
				Station:       detail.Item.Station,
				Status:        model.OrderItemStatusAntri,
			},
			Options: selected,
		}
		subtotal += line.HargaSatuan() * int64(line.Item.Qty)
		lines = append(lines, line)
	}

	metode, diterima, kembalian, err := hitungPembayaran(in.Metode, subtotal, in.Diterima)
	if err != nil {
		return nil, err
	}

	tipe := strings.TrimSpace(in.Tipe)
	if tipe == "" {
		tipe = model.OrderTypeDineIn
	}
	if tipe != model.OrderTypeDineIn && tipe != model.OrderTypeTakeAway {
		tipe = model.OrderTypeDineIn
	}

	nomor, err := s.store.NextNomor(ctx, tanggalKey(now))
	if err != nil {
		return nil, storageErr(err)
	}

	dibayar := now
	result := &CreateOrderResult{
		NomorUrut:  nomor,
		NomorLabel: labelNomor(nomor),
		Subtotal:   subtotal,
		Total:      subtotal,
		Kembalian:  kembalian,
		Metode:     metode,
		Status:     model.OrderStatusDibayar,
	}

	rec := &model.OrderRecord{
		Order: &model.Order{
			Tanggal:       now,
			NomorUrut:     nomor,
			NomorLabel:    result.NomorLabel,
			Tipe:          tipe,
			TableID:       in.TableID,
			KasirID:       kasirID,
			NamaPelanggan: strings.TrimSpace(in.NamaPelanggan),
			Status:        model.OrderStatusDibayar,
			Subtotal:      subtotal,
			Total:         subtotal,
			Catatan:       strings.TrimSpace(in.Catatan),
			DibuatPada:    now,
			DibayarPada:   &dibayar,
		},
		Lines: lines,
		Payment: &model.Payment{
			Metode:      metode,
			Jumlah:      subtotal,
			Diterima:    diterima,
			Kembalian:   kembalian,
			Status:      model.PaymentStatusLunas,
			Referensi:   strings.TrimSpace(in.Referensi),
			DibayarPada: &dibayar,
		},
		Logs: []*model.OrderStatusLog{
			{
				KeStatus: model.OrderStatusDibayar,
				UserID:   &kasirID,
				Waktu:    now,
			},
		},
	}

	if err := s.store.SaveOrder(ctx, rec); err != nil {
		return nil, storageErr(err)
	}
	result.OrderID = rec.Order.ID
	return result, nil
}

// ListOrders mengembalikan pesanan aktif atau seluruh pesanan pada satu tanggal.
func (s *POSService) ListOrders(ctx context.Context, scope, tanggal string) (*OrderList, error) {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		scope = OrderScopeActive
	}

	switch scope {
	case OrderScopeActive:
		// Daftar aktif hanya berisi pesanan hari ini agar layar kasir otomatis
		// kosong saat berganti hari; data lama tetap tersimpan untuk admin.
		recs, err := s.store.OrdersByDate(ctx, tanggalKey(time.Now().In(wib)))
		if err != nil {
			return nil, storageErr(err)
		}
		aktif := make([]*model.OrderRecord, 0, len(recs))
		for _, rec := range recs {
			if rec == nil || rec.Order == nil {
				continue
			}
			if rec.Order.Status == model.OrderStatusSelesai || rec.Order.Status == model.OrderStatusDibatalkan {
				continue
			}
			aktif = append(aktif, rec)
		}
		return &OrderList{Scope: scope, Orders: buildOrderViews(aktif)}, nil

	case OrderScopeHistory:
		hari := strings.TrimSpace(tanggal)
		if hari == "" {
			hari = tanggalKey(time.Now().In(wib))
		}
		if _, err := time.ParseInLocation("2006-01-02", hari, wib); err != nil {
			return nil, ErrTanggalTidakValid
		}
		recs, err := s.store.OrdersByDate(ctx, hari)
		if err != nil {
			return nil, storageErr(err)
		}
		return &OrderList{
			Scope:     scope,
			Tanggal:   hari,
			Orders:    buildOrderViews(recs),
			Ringkasan: ringkasanPesanan(hari, recs),
		}, nil

	default:
		return nil, ErrScopeTidakValid
	}
}

// ItemStation mengembalikan stasiun penyiapan sebuah item pesanan.
func (s *POSService) ItemStation(ctx context.Context, itemID int64) (string, bool) {
	station, found, err := s.store.ItemStation(ctx, itemID)
	if err != nil {
		return "", false
	}
	return station, found
}

// KDS mengembalikan antrean item yang belum siap untuk stasiun tertentu.
func (s *POSService) KDS(ctx context.Context, station string) ([]KDSOrder, error) {
	if station != model.StationBar && station != model.StationDapur {
		return nil, ErrStasiunTidakValid
	}

	// Antrean KDS juga dibatasi ke pesanan hari ini agar tiket lama tidak
	// menggantung di layar bar/dapur.
	orders, err := s.store.OrdersByDate(ctx, tanggalKey(time.Now().In(wib)))
	if err != nil {
		return nil, storageErr(err)
	}

	out := make([]KDSOrder, 0)
	for _, rec := range orders {
		if rec.Order.Status == model.OrderStatusSelesai || rec.Order.Status == model.OrderStatusDibatalkan {
			continue
		}

		items := make([]KDSItem, 0)
		for _, line := range rec.Lines {
			if line.Item.Station != station || line.Item.Status == model.OrderItemStatusSiap {
				continue
			}
			items = append(items, kdsItem(line))
		}
		if len(items) == 0 {
			continue
		}
		out = append(out, kdsOrder(rec, items))
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].DibuatPada.Equal(out[j].DibuatPada) {
			return out[i].NomorLabel < out[j].NomorLabel
		}
		return out[i].DibuatPada.Before(out[j].DibuatPada)
	})
	return out, nil
}

// UpdateItemStatus memproses item di KDS. Pesanan otomatis menjadi siap bila
// seluruh itemnya sudah siap.
func (s *POSService) UpdateItemStatus(ctx context.Context, itemID int64, status string) (*KDSOrder, error) {
	if status != model.OrderItemStatusDiproses && status != model.OrderItemStatusSiap {
		return nil, ErrStatusTidakValid
	}

	now := time.Now().In(wib)
	rec, ok, err := s.store.UpdateItemStatus(ctx, itemID, status, now)
	if err != nil {
		return nil, storageErr(err)
	}
	if !ok {
		return nil, ErrItemTidakDitemukan
	}

	if semuaSiap(rec) && rec.Order.Status != model.OrderStatusSiap && rec.Order.Status != model.OrderStatusSelesai {
		updated, found, err := s.store.UpdateOrderStatus(ctx, rec.Order.ID, model.OrderStatusSiap, now)
		if err != nil {
			return nil, storageErr(err)
		}
		if found {
			rec = updated
		}
	}

	items := make([]KDSItem, 0, len(rec.Lines))
	for _, line := range rec.Lines {
		items = append(items, kdsItem(line))
	}
	order := kdsOrder(rec, items)
	return &order, nil
}

// FinishOrder menandai pesanan yang sudah siap sebagai selesai.
func (s *POSService) FinishOrder(ctx context.Context, orderID int64) (*KDSOrder, error) {
	target, err := s.store.FindOrder(ctx, orderID)
	if err != nil {
		return nil, storageErr(err)
	}
	if target == nil {
		return nil, ErrOrderTidakDitemukan
	}
	if target.Order.Status != model.OrderStatusSiap {
		return nil, ErrStatusTidakValid
	}

	rec, ok, err := s.store.UpdateOrderStatus(ctx, orderID, model.OrderStatusSelesai, time.Now().In(wib))
	if err != nil {
		return nil, storageErr(err)
	}
	if !ok {
		return nil, ErrOrderTidakDitemukan
	}

	items := make([]KDSItem, 0, len(rec.Lines))
	for _, line := range rec.Lines {
		items = append(items, kdsItem(line))
	}
	order := kdsOrder(rec, items)
	return &order, nil
}

// bisaRefund menentukan apakah pesanan memenuhi syarat refund penuh: sudah
// dibayar lunas dan belum disentuh KDS (semua item masih antri).
func bisaRefund(rec *model.OrderRecord) bool {
	if rec == nil || rec.Order == nil {
		return false
	}
	if rec.Order.Status != model.OrderStatusDibayar {
		return false
	}
	if rec.Payment == nil || rec.Payment.Status != model.PaymentStatusLunas {
		return false
	}
	if len(rec.Lines) == 0 {
		return false
	}
	item := 0
	for _, line := range rec.Lines {
		if line.Item == nil {
			continue
		}
		item++
		if line.Item.Status != model.OrderItemStatusAntri || line.Item.MulaiPada != nil || line.Item.SiapPada != nil {
			return false
		}
	}
	return item > 0
}

// RefundOrder membatalkan pesanan yang sudah dibayar dan menandai pembayarannya
// sebagai refund. Pesanan yang sudah diproses KDS tidak boleh direfund.
func (s *POSService) RefundOrder(ctx context.Context, orderID int64, alasan string, userID int64) (*OrderView, error) {
	alasan = strings.TrimSpace(alasan)
	if alasan == "" || len([]rune(alasan)) > 500 {
		return nil, ErrAlasanRefundTidakValid
	}

	target, err := s.store.FindOrder(ctx, orderID)
	if err != nil {
		return nil, storageErr(err)
	}
	if target == nil {
		return nil, ErrOrderTidakDitemukan
	}
	if !bisaRefund(target) {
		return nil, ErrRefundTidakBoleh
	}

	rec, ok, err := s.store.RefundOrder(ctx, orderID, alasan, userID, time.Now().In(wib))
	if err != nil {
		return nil, storageErr(err)
	}
	if !ok {
		return nil, ErrRefundTidakBoleh
	}

	view := orderView(rec)
	return &view, nil
}

func pilihOpsi(detail model.MenuItemDetail, optionIDs []int64) ([]*model.OrderItemOption, error) {
	type opsiGrup struct {
		option model.Option
		group  model.OptionGroup
	}

	allowed := make(map[int64]opsiGrup)
	for _, group := range detail.Groups {
		for _, option := range group.Options {
			allowed[option.ID] = opsiGrup{option: option, group: group.Group}
		}
	}

	terpilih := make(map[int64]bool)
	perGrup := make(map[int64]int)
	selected := make([]*model.OrderItemOption, 0, len(optionIDs))

	for _, id := range optionIDs {
		if terpilih[id] {
			continue
		}
		entry, ok := allowed[id]
		if !ok {
			return nil, ErrOpsiTidakValid
		}
		terpilih[id] = true
		perGrup[entry.group.ID]++
		selected = append(selected, &model.OrderItemOption{
			OptionID:         entry.option.ID,
			NamaSnapshot:     entry.option.Nama,
			TambahanSnapshot: entry.option.TambahanHarga,
		})
	}

	for _, group := range detail.Groups {
		jumlah := perGrup[group.Group.ID]
		if group.Group.Wajib && jumlah == 0 {
			return nil, ErrOpsiWajib
		}
		if group.Group.MaksPilih > 0 && jumlah > group.Group.MaksPilih {
			return nil, ErrOpsiTidakValid
		}
	}

	return selected, nil
}

func semuaSiap(rec *model.OrderRecord) bool {
	if len(rec.Lines) == 0 {
		return false
	}
	for _, line := range rec.Lines {
		if line.Item.Status != model.OrderItemStatusSiap {
			return false
		}
	}
	return true
}

func kdsItem(line model.OrderLine) KDSItem {
	opsi := make([]string, 0, len(line.Options))
	for _, option := range line.Options {
		opsi = append(opsi, option.NamaSnapshot)
	}
	return KDSItem{
		ID:      line.Item.ID,
		Nama:    line.Item.NamaSnapshot,
		Qty:     line.Item.Qty,
		Catatan: line.Item.Catatan,
		Station: line.Item.Station,
		Status:  line.Item.Status,
		Opsi:    opsi,
	}
}

func kdsOrder(rec *model.OrderRecord, items []KDSItem) KDSOrder {
	return KDSOrder{
		OrderID:       rec.Order.ID,
		NomorLabel:    rec.Order.NomorLabel,
		NamaPelanggan: rec.Order.NamaPelanggan,
		Tipe:          rec.Order.Tipe,
		Status:        rec.Order.Status,
		DibuatPada:    rec.Order.DibuatPada,
		BisaRefund:    bisaRefund(rec),
		Items:         items,
	}
}

func buildOrderViews(recs []*model.OrderRecord) []OrderView {
	views := make([]OrderView, 0, len(recs))
	for _, rec := range recs {
		if rec == nil || rec.Order == nil {
			continue
		}
		views = append(views, orderView(rec))
	}

	sort.SliceStable(views, func(i, j int) bool {
		if views[i].DibuatPada.Equal(views[j].DibuatPada) {
			return views[i].OrderID > views[j].OrderID
		}
		return views[i].DibuatPada.After(views[j].DibuatPada)
	})
	return views
}

func orderView(rec *model.OrderRecord) OrderView {
	items := make([]OrderItemView, 0, len(rec.Lines))
	for _, line := range rec.Lines {
		if line.Item == nil {
			continue
		}
		opsi := make([]string, 0, len(line.Options))
		for _, option := range line.Options {
			opsi = append(opsi, option.NamaSnapshot)
		}
		harga := line.HargaSatuan()
		items = append(items, OrderItemView{
			ID:       line.Item.ID,
			Nama:     line.Item.NamaSnapshot,
			Qty:      line.Item.Qty,
			Harga:    harga,
			Subtotal: harga * int64(line.Item.Qty),
			Catatan:  line.Item.Catatan,
			Station:  line.Item.Station,
			Status:   line.Item.Status,
			Opsi:     opsi,
		})
	}

	metode := ""
	if rec.Payment != nil {
		metode = rec.Payment.Metode
	}
	return OrderView{
		OrderID:       rec.Order.ID,
		NomorLabel:    rec.Order.NomorLabel,
		Tipe:          rec.Order.Tipe,
		NamaPelanggan: rec.Order.NamaPelanggan,
		Status:        rec.Order.Status,
		Total:         rec.Order.Total,
		Metode:        metode,
		DibuatPada:    rec.Order.DibuatPada,
		SelesaiPada:   rec.Order.SelesaiPada,
		BisaRefund:    bisaRefund(rec),
		Items:         items,
	}
}

func ringkasanPesanan(tanggal string, recs []*model.OrderRecord) *OrderSummary {
	out := &OrderSummary{Tanggal: tanggal}
	for _, rec := range recs {
		if rec == nil || rec.Order == nil {
			continue
		}
		out.JumlahPesanan++

		if rec.Order.Status == model.OrderStatusDibatalkan {
			out.Dibatalkan++
			continue
		}

		out.Total += rec.Order.Total
		if rec.Payment == nil {
			continue
		}
		switch rec.Payment.Metode {
		case model.PaymentMethodTunai:
			out.Tunai += rec.Payment.Jumlah
		case model.PaymentMethodQRIS:
			out.QRIS += rec.Payment.Jumlah
		}
	}
	return out
}

func labelNomor(nomor int) string {
	return fmt.Sprintf("KSR-%03d", nomor)
}

func tanggalKey(t time.Time) string {
	return t.In(wib).Format("2006-01-02")
}
