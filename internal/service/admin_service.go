package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository"
)

// Kesalahan aturan bisnis dashboard admin.
var (
	ErrAdminValidasi        = errors.New("data tidak valid")
	ErrAdminDuplikat        = errors.New("data sudah ada")
	ErrAdminTidakDitemukan  = errors.New("data tidak ditemukan")
	ErrAdminKategoriDipakai = errors.New("kategori masih dipakai menu")
	ErrAdminAdminTerakhir   = errors.New("admin aktif terakhir tidak boleh dinonaktifkan")
	ErrAdminDiriSendiri     = errors.New("tidak dapat mengubah peran atau menonaktifkan akun sendiri")
	ErrAdminRentang         = errors.New("rentang tanggal tidak valid")
)

// AdminStore adalah penyimpanan menu dan laporan yang dibutuhkan dashboard admin.
type AdminStore interface {
	AdminMenu(ctx context.Context) (model.MenuData, error)
	CreateCategory(ctx context.Context, nama string, urutan int) (model.Category, error)
	UpdateCategory(ctx context.Context, id int64, nama string, urutan int) (model.Category, error)
	DeleteCategory(ctx context.Context, id int64) error
	CreateMenuItem(ctx context.Context, item model.MenuItem) (model.MenuItem, error)
	UpdateMenuItem(ctx context.Context, item model.MenuItem) (model.MenuItem, error)
	SetMenuItemStatus(ctx context.Context, id int64, tersedia, aktif *bool) error
	SaveMenuImage(ctx context.Context, menuItemID int64, mime string, data []byte) error
	DeleteMenuImage(ctx context.Context, menuItemID int64) error
	OrdersBetween(ctx context.Context, from, to string) ([]*model.OrderRecord, error)
}

// StaffStore adalah penyimpanan akun staf yang dibutuhkan dashboard admin.
type StaffStore interface {
	ListUsers(ctx context.Context) ([]*model.User, error)
	FindUser(ctx context.Context, id int64) (*model.User, error)
	CreateUser(ctx context.Context, user *model.User) (*model.User, error)
	UpdateUser(ctx context.Context, user *model.User) (*model.User, error)
	UpdateUserPIN(ctx context.Context, id int64, pinHash string) error
	CountActiveAdmins(ctx context.Context) (int, error)
}

// AdminService mengatur pengelolaan menu, staf, dan laporan untuk admin.
type AdminService struct {
	store  AdminStore
	staff  StaffStore
	maxDay time.Duration
}

// NewAdminService membuat layanan admin dengan store menu/laporan dan staf.
func NewAdminService(store AdminStore, staff StaffStore) *AdminService {
	return &AdminService{store: store, staff: staff, maxDay: 366 * 24 * time.Hour}
}

// MenuItemInput adalah data formulir tambah/ubah menu.
type MenuItemInput struct {
	Nama       string `json:"nama"`
	CategoryID int64  `json:"kategori_id"`
	Deskripsi  string `json:"deskripsi"`
	Harga      int64  `json:"harga"`
	Station    string `json:"station"`
	GambarURL  string `json:"gambar"`
	Tersedia   *bool  `json:"tersedia"`
	Aktif      *bool  `json:"aktif"`
}

// CategoryInput adalah data formulir tambah/ubah kategori.
type CategoryInput struct {
	Nama   string `json:"nama"`
	Urutan int    `json:"urutan"`
}

// StaffInput adalah data formulir tambah/ubah staf.
type StaffInput struct {
	Nama     string `json:"nama"`
	Username string `json:"username"`
	Role     string `json:"role"`
	PIN      string `json:"pin"`
	Aktif    *bool  `json:"aktif"`
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,31}$`)

func adminValid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrAdminValidasi, fmt.Sprintf(format, args...))
}

func mapAdminStoreError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrDuplicate):
		return ErrAdminDuplikat
	case errors.Is(err, repository.ErrNotFound):
		return ErrAdminTidakDitemukan
	case errors.Is(err, repository.ErrInUse):
		return ErrAdminKategoriDipakai
	default:
		return storageErr(err)
	}
}

// Menu mengembalikan seluruh menu termasuk yang nonaktif.
func (s *AdminService) Menu(ctx context.Context) (model.MenuData, error) {
	data, err := s.store.AdminMenu(ctx)
	if err != nil {
		return model.MenuData{}, mapAdminStoreError(err)
	}
	return data, nil
}

// CreateMenu menambahkan menu baru setelah validasi.
func (s *AdminService) CreateMenu(ctx context.Context, in MenuItemInput) (*model.MenuItem, error) {
	item, err := s.prepareMenuItem(ctx, 0, in)
	if err != nil {
		return nil, err
	}
	created, err := s.store.CreateMenuItem(ctx, item)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return &created, nil
}

// UpdateMenu mengubah menu yang sudah ada.
func (s *AdminService) UpdateMenu(ctx context.Context, id int64, in MenuItemInput) (*model.MenuItem, error) {
	if id <= 0 {
		return nil, ErrAdminTidakDitemukan
	}
	item, err := s.prepareMenuItem(ctx, id, in)
	if err != nil {
		return nil, err
	}
	updated, err := s.store.UpdateMenuItem(ctx, item)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return &updated, nil
}

// SetMenuStatus mengubah status tersedia dan/atau aktif sebuah menu.
func (s *AdminService) SetMenuStatus(ctx context.Context, id int64, tersedia, aktif *bool) error {
	if id <= 0 {
		return ErrAdminTidakDitemukan
	}
	if tersedia == nil && aktif == nil {
		return adminValid("status menu tidak boleh kosong")
	}
	if err := s.store.SetMenuItemStatus(ctx, id, tersedia, aktif); err != nil {
		return mapAdminStoreError(err)
	}
	return nil
}

func (s *AdminService) prepareMenuItem(ctx context.Context, id int64, in MenuItemInput) (model.MenuItem, error) {
	nama := strings.TrimSpace(in.Nama)
	if nama == "" {
		return model.MenuItem{}, adminValid("nama menu wajib diisi")
	}
	if len([]rune(nama)) > 80 {
		return model.MenuItem{}, adminValid("nama menu maksimal 80 karakter")
	}
	if in.Harga < 0 {
		return model.MenuItem{}, adminValid("harga tidak boleh negatif")
	}
	if in.Harga > 100_000_000 {
		return model.MenuItem{}, adminValid("harga terlalu besar")
	}
	if in.Station != model.StationBar && in.Station != model.StationDapur {
		return model.MenuItem{}, adminValid("stasiun harus bar atau dapur")
	}
	if len([]rune(in.Deskripsi)) > 500 {
		return model.MenuItem{}, adminValid("deskripsi maksimal 500 karakter")
	}
	gambar := strings.TrimSpace(in.GambarURL)
	if gambar != "" && !strings.HasPrefix(gambar, "/static/") &&
		!strings.HasPrefix(gambar, "http://") && !strings.HasPrefix(gambar, "https://") {
		return model.MenuItem{}, adminValid("gambar harus path /static/ atau URL http(s)")
	}
	if len(gambar) > 500 {
		return model.MenuItem{}, adminValid("gambar maksimal 500 karakter")
	}

	menu, err := s.store.AdminMenu(ctx)
	if err != nil {
		return model.MenuItem{}, mapAdminStoreError(err)
	}
	foundCategory := false
	for _, category := range menu.Categories {
		if category.ID == in.CategoryID {
			foundCategory = true
			break
		}
	}
	if !foundCategory {
		return model.MenuItem{}, adminValid("kategori tidak ditemukan")
	}

	tersedia := true
	aktif := true
	item := model.MenuItem{
		Nama:       nama,
		CategoryID: in.CategoryID,
		Deskripsi:  strings.TrimSpace(in.Deskripsi),
		Harga:      in.Harga,
		Station:    in.Station,
		GambarURL:  gambar,
	}

	if id > 0 {
		existing := findMenuItem(menu.Items, id)
		if existing == nil {
			return model.MenuItem{}, ErrAdminTidakDitemukan
		}
		item.ID = existing.ID
		tersedia = existing.Tersedia
		aktif = existing.Aktif
		// Foto kini diunggah terpisah; pertahankan path gambar lama sebagai
		// cadangan bila formulir tidak mengirimkannya.
		if gambar == "" {
			item.GambarURL = existing.GambarURL
		}
	}
	if in.Tersedia != nil {
		tersedia = *in.Tersedia
	}
	if in.Aktif != nil {
		aktif = *in.Aktif
	}
	item.Tersedia = tersedia
	item.Aktif = aktif
	return item, nil
}

func findMenuItem(items []model.MenuItemDetail, id int64) *model.MenuItem {
	for i := range items {
		if items[i].Item.ID == id {
			item := items[i].Item
			return &item
		}
	}
	return nil
}

// CreateCategory menambahkan kategori menu baru.
func (s *AdminService) CreateCategory(ctx context.Context, in CategoryInput) (*model.Category, error) {
	nama, urutan, err := validateCategory(in)
	if err != nil {
		return nil, err
	}
	category, err := s.store.CreateCategory(ctx, nama, urutan)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return &category, nil
}

// UpdateCategory mengubah kategori menu.
func (s *AdminService) UpdateCategory(ctx context.Context, id int64, in CategoryInput) (*model.Category, error) {
	if id <= 0 {
		return nil, ErrAdminTidakDitemukan
	}
	nama, urutan, err := validateCategory(in)
	if err != nil {
		return nil, err
	}
	category, err := s.store.UpdateCategory(ctx, id, nama, urutan)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return &category, nil
}

// DeleteCategory menghapus kategori yang belum dipakai menu.
func (s *AdminService) DeleteCategory(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrAdminTidakDitemukan
	}
	if err := s.store.DeleteCategory(ctx, id); err != nil {
		return mapAdminStoreError(err)
	}
	return nil
}

func validateCategory(in CategoryInput) (string, int, error) {
	nama := strings.TrimSpace(in.Nama)
	if nama == "" {
		return "", 0, adminValid("nama kategori wajib diisi")
	}
	if len([]rune(nama)) > 60 {
		return "", 0, adminValid("nama kategori maksimal 60 karakter")
	}
	if in.Urutan < 0 || in.Urutan > 9999 {
		return "", 0, adminValid("urutan kategori harus 0-9999")
	}
	return nama, in.Urutan, nil
}

// UploadMenuImage memvalidasi lalu menyimpan foto menu ke database.
func (s *AdminService) UploadMenuImage(ctx context.Context, id int64, data []byte) (string, error) {
	if id <= 0 {
		return "", ErrAdminTidakDitemukan
	}
	mime, err := validasiGambar(data)
	if err != nil {
		return "", adminValid("%s", err.Error())
	}
	if err := s.store.SaveMenuImage(ctx, id, mime, data); err != nil {
		return "", mapAdminStoreError(err)
	}
	return mime, nil
}

// DeleteMenuImage menghapus foto menu dari database.
func (s *AdminService) DeleteMenuImage(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrAdminTidakDitemukan
	}
	if err := s.store.DeleteMenuImage(ctx, id); err != nil {
		return mapAdminStoreError(err)
	}
	return nil
}

// Users mengembalikan seluruh staf.
func (s *AdminService) Users(ctx context.Context) ([]*model.User, error) {
	users, err := s.staff.ListUsers(ctx)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return users, nil
}

// CreateStaff membuat akun staf baru dengan PIN ter-hash.
func (s *AdminService) CreateStaff(ctx context.Context, in StaffInput) (*model.User, error) {
	nama, username, role, err := validateStaff(in)
	if err != nil {
		return nil, err
	}
	if !validPIN(strings.TrimSpace(in.PIN)) {
		return nil, adminValid("PIN harus 6 digit angka")
	}
	hash, err := HashPIN(strings.TrimSpace(in.PIN))
	if err != nil {
		return nil, storageErr(err)
	}
	aktif := true
	if in.Aktif != nil {
		aktif = *in.Aktif
	}
	user, err := s.staff.CreateUser(ctx, &model.User{
		Nama:     nama,
		Username: username,
		PinHash:  hash,
		Role:     role,
		Aktif:    aktif,
	})
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return user, nil
}

// UpdateStaff mengubah data staf dengan proteksi akun admin terakhir.
func (s *AdminService) UpdateStaff(ctx context.Context, id int64, in StaffInput, actorID int64) (*model.User, error) {
	if id <= 0 {
		return nil, ErrAdminTidakDitemukan
	}
	nama, username, role, err := validateStaff(in)
	if err != nil {
		return nil, err
	}

	target, err := s.staff.FindUser(ctx, id)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	if target == nil {
		return nil, ErrAdminTidakDitemukan
	}

	aktif := target.Aktif
	if in.Aktif != nil {
		aktif = *in.Aktif
	}

	if actorID == id && (role != model.RoleAdmin || !aktif) {
		return nil, ErrAdminDiriSendiri
	}
	if target.Role == model.RoleAdmin && target.Aktif && (role != model.RoleAdmin || !aktif) {
		count, err := s.staff.CountActiveAdmins(ctx)
		if err != nil {
			return nil, mapAdminStoreError(err)
		}
		if count <= 1 {
			return nil, ErrAdminAdminTerakhir
		}
	}

	updated, err := s.staff.UpdateUser(ctx, &model.User{
		ID:       id,
		Nama:     nama,
		Username: username,
		Role:     role,
		Aktif:    aktif,
	})
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return updated, nil
}

// ResetPIN mengganti PIN staf dengan hash baru.
func (s *AdminService) ResetPIN(ctx context.Context, id int64, pin string) error {
	if id <= 0 {
		return ErrAdminTidakDitemukan
	}
	pin = strings.TrimSpace(pin)
	if !validPIN(pin) {
		return adminValid("PIN harus 6 digit angka")
	}
	hash, err := HashPIN(pin)
	if err != nil {
		return storageErr(err)
	}
	if err := s.staff.UpdateUserPIN(ctx, id, hash); err != nil {
		return mapAdminStoreError(err)
	}
	return nil
}

func validateStaff(in StaffInput) (string, string, string, error) {
	nama := strings.TrimSpace(in.Nama)
	if nama == "" {
		return "", "", "", adminValid("nama staf wajib diisi")
	}
	if len([]rune(nama)) > 80 {
		return "", "", "", adminValid("nama staf maksimal 80 karakter")
	}
	username := strings.ToLower(strings.TrimSpace(in.Username))
	if !usernamePattern.MatchString(username) {
		return "", "", "", adminValid("username 3-32 karakter, hanya huruf kecil, angka, titik, garis bawah, atau strip")
	}
	role := strings.TrimSpace(in.Role)
	if !validRole(role) {
		return "", "", "", adminValid("peran staf tidak valid")
	}
	return nama, username, role, nil
}

func validRole(role string) bool {
	switch role {
	case model.RoleAdmin, model.RoleKasir, model.RoleBarista, model.RoleKoki:
		return true
	default:
		return false
	}
}

// Summary mengembalikan ringkasan penjualan hari ini.
func (s *AdminService) Summary(ctx context.Context, now time.Time) (*SalesSummary, error) {
	hari := tanggalKey(now)
	recs, err := s.store.OrdersBetween(ctx, hari, hari)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return summarizeOrders(hari, recs), nil
}

// SummaryForDate mengembalikan ringkasan penjualan pada tanggal tertentu.
func (s *AdminService) SummaryForDate(ctx context.Context, tanggal string) (*SalesSummary, error) {
	hari := strings.TrimSpace(tanggal)
	if _, err := time.ParseInLocation("2006-01-02", hari, wib); err != nil {
		return nil, adminValid("tanggal tidak valid")
	}
	recs, err := s.store.OrdersBetween(ctx, hari, hari)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	return summarizeOrders(hari, recs), nil
}

// Report menghitung laporan penjualan untuk rentang tanggal.
func (s *AdminService) Report(ctx context.Context, from, to string) (*SalesReport, error) {
	start, end, dari, sampai, err := s.rangeDates(from, to)
	if err != nil {
		return nil, err
	}
	recs, err := s.store.OrdersBetween(ctx, dari, sampai)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}

	out := &SalesReport{
		Dari:         dari,
		Sampai:       sampai,
		PerMetode:    []MetodeRow{},
		PerStatus:    map[string]int{},
		ItemTerlaris: []ItemTerlaris{},
		PerHari:      []DailySalesRow{},
	}

	hari := map[string]*DailySalesRow{}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		hari[key] = &DailySalesRow{Tanggal: key}
	}

	metode := map[string]*MetodeRow{}
	items := map[string]*ItemTerlaris{}

	for _, rec := range recs {
		if rec == nil || rec.Order == nil {
			continue
		}
		key := rec.Order.Tanggal.In(wib).Format("2006-01-02")
		row, ok := hari[key]
		if !ok {
			row = &DailySalesRow{Tanggal: key}
			hari[key] = row
		}
		out.PerStatus[rec.Order.Status]++

		if rec.Order.Status == model.OrderStatusDibatalkan {
			out.Dibatalkan++
			row.Dibatalkan++
			continue
		}

		out.JumlahPesanan++
		out.TotalPenjualan += rec.Order.Total
		row.JumlahPesanan++
		row.Total += rec.Order.Total

		if rec.Payment != nil {
			metodeRow, ok := metode[rec.Payment.Metode]
			if !ok {
				metodeRow = &MetodeRow{Metode: rec.Payment.Metode}
				metode[rec.Payment.Metode] = metodeRow
			}
			metodeRow.Jumlah++
			metodeRow.Total += rec.Payment.Jumlah
		}

		for _, line := range rec.Lines {
			if line.Item == nil {
				continue
			}
			itemRow, ok := items[line.Item.NamaSnapshot]
			if !ok {
				itemRow = &ItemTerlaris{Nama: line.Item.NamaSnapshot}
				items[line.Item.NamaSnapshot] = itemRow
			}
			itemRow.Qty += line.Item.Qty
			itemRow.Omzet += line.HargaSatuan() * int64(line.Item.Qty)
		}
	}

	if out.JumlahPesanan > 0 {
		out.RataRata = out.TotalPenjualan / int64(out.JumlahPesanan)
	}

	keys := make([]string, 0, len(hari))
	for key := range hari {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		out.PerHari = append(out.PerHari, *hari[key])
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
	if len(out.ItemTerlaris) > 10 {
		out.ItemTerlaris = out.ItemTerlaris[:10]
	}

	return out, nil
}

// RangeOrders mengembalikan seluruh pesanan pada rentang tanggal untuk ekspor.
func (s *AdminService) RangeOrders(ctx context.Context, from, to string) ([]OrderView, error) {
	_, _, dari, sampai, err := s.rangeDates(from, to)
	if err != nil {
		return nil, err
	}
	recs, err := s.store.OrdersBetween(ctx, dari, sampai)
	if err != nil {
		return nil, mapAdminStoreError(err)
	}
	views := buildOrderViews(recs)
	sort.SliceStable(views, func(i, j int) bool {
		if views[i].DibuatPada.Equal(views[j].DibuatPada) {
			return views[i].OrderID < views[j].OrderID
		}
		return views[i].DibuatPada.Before(views[j].DibuatPada)
	})
	return views, nil
}

func (s *AdminService) rangeDates(from, to string) (time.Time, time.Time, string, string, error) {
	from = strings.TrimSpace(from)
	to = strings.TrimSpace(to)
	if from == "" {
		from = tanggalKey(time.Now().In(wib))
	}
	if to == "" {
		to = from
	}
	start, err := time.ParseInLocation("2006-01-02", from, wib)
	if err != nil {
		return time.Time{}, time.Time{}, "", "", adminValid("tanggal awal tidak valid")
	}
	end, err := time.ParseInLocation("2006-01-02", to, wib)
	if err != nil {
		return time.Time{}, time.Time{}, "", "", adminValid("tanggal akhir tidak valid")
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, "", "", fmt.Errorf("%w: tanggal akhir tidak boleh sebelum tanggal awal", ErrAdminRentang)
	}
	if end.Sub(start) > s.maxDay {
		return time.Time{}, time.Time{}, "", "", fmt.Errorf("%w: rentang maksimal 366 hari", ErrAdminRentang)
	}
	return start, end, start.Format("2006-01-02"), end.Format("2006-01-02"), nil
}
