package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"landing-page-pkl/internal/database"
	"landing-page-pkl/internal/model"
)

var wibZone = time.FixedZone("WIB", 7*60*60)

// PostgresPOSStore menyimpan menu dan pesanan kasir di PostgreSQL.
type PostgresPOSStore struct {
	db *database.DB
}

// NewPostgresPOSStore membuat store PostgreSQL untuk layanan kasir.
func NewPostgresPOSStore(db *database.DB) *PostgresPOSStore {
	return &PostgresPOSStore{db: db}
}

func (s *PostgresPOSStore) pool() *pgxpool.Pool {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Pool()
}

// each menjalankan query dan memanggil scan untuk setiap baris; rows selalu ditutup.
func (s *PostgresPOSStore) each(ctx context.Context, query string, args []any, scan func(rows pgx.Rows) error) error {
	pool := s.pool()
	if pool == nil {
		return ErrDatabaseUnavailable
	}
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// Menu mengambil kategori, menu beserta grup opsi, dan meja.
func (s *PostgresPOSStore) Menu(ctx context.Context) (model.MenuData, error) {
	return s.menu(ctx, true)
}

// menu memuat data menu. onlyActive=true hanya mengambil menu aktif untuk POS;
// false dipakai dashboard admin agar menu nonaktif tetap terlihat.
func (s *PostgresPOSStore) menu(ctx context.Context, onlyActive bool) (model.MenuData, error) {
	data := model.MenuData{
		Categories: []model.Category{},
		Items:      []model.MenuItemDetail{},
		Tables:     []model.DiningTable{},
	}

	err := s.each(ctx, `SELECT id, nama, urutan FROM categories ORDER BY urutan, id`, nil, func(rows pgx.Rows) error {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Nama, &c.Urutan); err != nil {
			return err
		}
		data.Categories = append(data.Categories, c)
		return nil
	})
	if err != nil {
		return data, fmt.Errorf("query kategori: %w", err)
	}

	optionsByGroup := map[int64][]model.Option{}
	err = s.each(ctx, `SELECT id, group_id, nama, tambahan_harga FROM options ORDER BY group_id, id`, nil, func(rows pgx.Rows) error {
		var o model.Option
		if err := rows.Scan(&o.ID, &o.GroupID, &o.Nama, &o.TambahanHarga); err != nil {
			return err
		}
		optionsByGroup[o.GroupID] = append(optionsByGroup[o.GroupID], o)
		return nil
	})
	if err != nil {
		return data, fmt.Errorf("query opsi: %w", err)
	}

	groupsByItem := map[int64][]model.OptionGroupDetail{}
	err = s.each(ctx, `
		SELECT mog.menu_item_id, g.id, g.nama, g.wajib, g.maks_pilih
		FROM menu_item_option_groups mog
		JOIN option_groups g ON g.id = mog.option_group_id
		ORDER BY mog.menu_item_id, g.id`, nil, func(rows pgx.Rows) error {
		var itemID int64
		var g model.OptionGroup
		if err := rows.Scan(&itemID, &g.ID, &g.Nama, &g.Wajib, &g.MaksPilih); err != nil {
			return err
		}
		groupsByItem[itemID] = append(groupsByItem[itemID], model.OptionGroupDetail{
			Group:   g,
			Options: optionsByGroup[g.ID],
		})
		return nil
	})
	if err != nil {
		return data, fmt.Errorf("query grup opsi: %w", err)
	}

	query := `
		SELECT m.id, m.category_id, m.nama, m.deskripsi, m.harga, m.station,
		       m.tersedia, m.aktif, m.gambar_url,
		       (mi.menu_item_id IS NOT NULL) AS gambar_ada,
		       COALESCE((EXTRACT(EPOCH FROM mi.diubah_pada) * 1000000)::BIGINT, 0) AS gambar_versi
		FROM menu_items m
		LEFT JOIN menu_images mi ON mi.menu_item_id = m.id`
	if onlyActive {
		query += ` WHERE m.aktif = TRUE`
	}
	query += ` ORDER BY m.id`

	err = s.each(ctx, query, nil, func(rows pgx.Rows) error {
		var m model.MenuItem
		if err := rows.Scan(&m.ID, &m.CategoryID, &m.Nama, &m.Deskripsi, &m.Harga, &m.Station,
			&m.Tersedia, &m.Aktif, &m.GambarURL, &m.GambarAda, &m.GambarVersi); err != nil {
			return err
		}
		data.Items = append(data.Items, model.MenuItemDetail{
			Item:   m,
			Groups: groupsByItem[m.ID],
		})
		return nil
	})
	if isUndefinedTable(err) {
		// Migrasi 003 belum dijalankan: tetap tampilkan menu tanpa foto database.
		return s.menuTanpaGambar(ctx, data, onlyActive, groupsByItem)
	}
	if err != nil {
		return data, fmt.Errorf("query menu: %w", err)
	}

	err = s.each(ctx, `SELECT id, nomor, kapasitas FROM dining_tables ORDER BY nomor`, nil, func(rows pgx.Rows) error {
		var t model.DiningTable
		if err := rows.Scan(&t.ID, &t.Nomor, &t.Kapasitas); err != nil {
			return err
		}
		data.Tables = append(data.Tables, t)
		return nil
	})
	if err != nil {
		return data, fmt.Errorf("query meja: %w", err)
	}

	return data, nil
}

// menuTanpaGambar adalah jalur cadangan bila tabel menu_images belum ada
// (migrasi 003 belum dijalankan). Menu tetap tampil dengan gambar_url lama.
func (s *PostgresPOSStore) menuTanpaGambar(ctx context.Context, data model.MenuData, onlyActive bool, groupsByItem map[int64][]model.OptionGroupDetail) (model.MenuData, error) {
	query := `SELECT id, category_id, nama, deskripsi, harga, station, tersedia, aktif, gambar_url FROM menu_items`
	if onlyActive {
		query += ` WHERE aktif = TRUE`
	}
	query += ` ORDER BY id`
	err := s.each(ctx, query, nil, func(rows pgx.Rows) error {
		var m model.MenuItem
		if err := rows.Scan(&m.ID, &m.CategoryID, &m.Nama, &m.Deskripsi, &m.Harga, &m.Station,
			&m.Tersedia, &m.Aktif, &m.GambarURL); err != nil {
			return err
		}
		data.Items = append(data.Items, model.MenuItemDetail{Item: m, Groups: groupsByItem[m.ID]})
		return nil
	})
	if err != nil {
		return data, fmt.Errorf("query menu: %w", err)
	}
	return data, nil
}

// isUndefinedTable menandai error PostgreSQL 42P01 (relasi belum ada).
func isUndefinedTable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42P01"
}

// MenuImage mengambil foto menu. Mengembalikan (nil, nil) bila tidak ada.
func (s *PostgresPOSStore) MenuImage(ctx context.Context, menuItemID int64) (*model.MenuImage, error) {
	pool := s.pool()
	if pool == nil {
		return nil, ErrDatabaseUnavailable
	}
	var img model.MenuImage
	err := pool.QueryRow(ctx,
		`SELECT menu_item_id, mime, data FROM menu_images WHERE menu_item_id = $1`,
		menuItemID,
	).Scan(&img.MenuItemID, &img.Mime, &img.Data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ambil gambar menu: %w", err)
	}
	return &img, nil
}

// SaveMenuImage menyimpan atau mengganti foto menu.
func (s *PostgresPOSStore) SaveMenuImage(ctx context.Context, menuItemID int64, mime string, data []byte) error {
	pool := s.pool()
	if pool == nil {
		return ErrDatabaseUnavailable
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO menu_images (menu_item_id, mime, data, diubah_pada)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (menu_item_id)
		DO UPDATE SET mime = EXCLUDED.mime, data = EXCLUDED.data, diubah_pada = NOW()`,
		menuItemID, mime, data,
	)
	if err != nil {
		return fmt.Errorf("simpan gambar menu: %w", mapPGError(err))
	}
	return nil
}

// DeleteMenuImage menghapus foto menu; tidak error bila tidak ada.
func (s *PostgresPOSStore) DeleteMenuImage(ctx context.Context, menuItemID int64) error {
	pool := s.pool()
	if pool == nil {
		return ErrDatabaseUnavailable
	}
	if _, err := pool.Exec(ctx, `DELETE FROM menu_images WHERE menu_item_id = $1`, menuItemID); err != nil {
		return fmt.Errorf("hapus gambar menu: %w", err)
	}
	return nil
}

// BackfillMenuImage menyimpan foto seed hanya bila menu belum punya foto.
func (s *PostgresPOSStore) BackfillMenuImage(ctx context.Context, gambarURL, mime string, data []byte) error {
	pool := s.pool()
	if pool == nil {
		return ErrDatabaseUnavailable
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO menu_images (menu_item_id, mime, data, diubah_pada)
		SELECT id, $2, $3, NOW() FROM menu_items WHERE gambar_url = $1
		ON CONFLICT (menu_item_id) DO NOTHING`,
		gambarURL, mime, data,
	)
	if err != nil {
		if isUndefinedTable(err) {
			return nil
		}
		return fmt.Errorf("backfill gambar menu: %w", err)
	}
	return nil
}

// PeekNomor mengembalikan nomor urut berikutnya tanpa menaikkan counter.
func (s *PostgresPOSStore) PeekNomor(ctx context.Context, tanggal string) (int, error) {
	pool := s.pool()
	if pool == nil {
		return 0, ErrDatabaseUnavailable
	}
	var nomor int
	err := pool.QueryRow(ctx,
		`SELECT COALESCE((SELECT terakhir FROM daily_counters WHERE tanggal = $1::date), 0) + 1`,
		tanggal,
	).Scan(&nomor)
	if err != nil {
		return 0, fmt.Errorf("query nomor berikutnya: %w", err)
	}
	return nomor, nil
}

// NextNomor menaikkan counter harian secara atomik lewat next_daily_number.
func (s *PostgresPOSStore) NextNomor(ctx context.Context, tanggal string) (int, error) {
	pool := s.pool()
	if pool == nil {
		return 0, ErrDatabaseUnavailable
	}
	var nomor int
	if err := pool.QueryRow(ctx, `SELECT next_daily_number($1::date)`, tanggal).Scan(&nomor); err != nil {
		return 0, fmt.Errorf("ambil nomor urut: %w", err)
	}
	return nomor, nil
}

// SaveOrder menyimpan pesanan lengkap dalam satu transaksi dan mengisi semua id.
func (s *PostgresPOSStore) SaveOrder(ctx context.Context, rec *model.OrderRecord) error {
	pool := s.pool()
	if pool == nil {
		return ErrDatabaseUnavailable
	}
	if rec == nil || rec.Order == nil {
		return errors.New("pesanan kosong")
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	o := rec.Order
	tanggal := o.Tanggal.In(wibZone).Format("2006-01-02")

	err = tx.QueryRow(ctx, `
		INSERT INTO orders (
			tanggal, nomor_urut, nomor_label, tipe, table_id, kasir_id, nama_pelanggan,
			status, subtotal, pajak, diskon, total, catatan,
			dibuat_pada, dibayar_pada, siap_pada, selesai_pada
		) VALUES ($1::date, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id`,
		tanggal, o.NomorUrut, o.NomorLabel, o.Tipe, o.TableID, o.KasirID, o.NamaPelanggan,
		o.Status, o.Subtotal, o.Pajak, o.Diskon, o.Total, o.Catatan,
		o.DibuatPada, o.DibayarPada, o.SiapPada, o.SelesaiPada,
	).Scan(&o.ID)
	if err != nil {
		return fmt.Errorf("simpan pesanan: %w", err)
	}

	for i := range rec.Lines {
		item := rec.Lines[i].Item
		if item == nil {
			continue
		}
		item.OrderID = o.ID
		err = tx.QueryRow(ctx, `
			INSERT INTO order_items (
				order_id, menu_item_id, nama_snapshot, harga_snapshot, qty, catatan,
				station, status, mulai_pada, siap_pada
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id`,
			item.OrderID, item.MenuItemID, item.NamaSnapshot, item.HargaSnapshot, item.Qty, item.Catatan,
			item.Station, item.Status, item.MulaiPada, item.SiapPada,
		).Scan(&item.ID)
		if err != nil {
			return fmt.Errorf("simpan item pesanan: %w", err)
		}

		for _, option := range rec.Lines[i].Options {
			if option == nil {
				continue
			}
			option.OrderItemID = item.ID
			err = tx.QueryRow(ctx, `
				INSERT INTO order_item_options (order_item_id, option_id, nama_snapshot, tambahan_snapshot)
				VALUES ($1, $2, $3, $4)
				RETURNING id`,
				option.OrderItemID, option.OptionID, option.NamaSnapshot, option.TambahanSnapshot,
			).Scan(&option.ID)
			if err != nil {
				return fmt.Errorf("simpan opsi item: %w", err)
			}
		}
	}

	if p := rec.Payment; p != nil {
		p.OrderID = o.ID
		err = tx.QueryRow(ctx, `
			INSERT INTO payments (order_id, metode, jumlah, diterima, kembalian, status, referensi, dibayar_pada)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id`,
			p.OrderID, p.Metode, p.Jumlah, p.Diterima, p.Kembalian, p.Status, p.Referensi, p.DibayarPada,
		).Scan(&p.ID)
		if err != nil {
			return fmt.Errorf("simpan pembayaran: %w", err)
		}
	}

	for _, entry := range rec.Logs {
		if entry == nil {
			continue
		}
		entry.OrderID = o.ID
		err = tx.QueryRow(ctx, `
			INSERT INTO order_status_logs (order_id, dari_status, ke_status, user_id, alasan, waktu)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id`,
			entry.OrderID, entry.DariStatus, entry.KeStatus, entry.UserID, entry.Alasan, entry.Waktu,
		).Scan(&entry.ID)
		if err != nil {
			return fmt.Errorf("simpan log status: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaksi: %w", err)
	}
	return nil
}

// ActiveOrders mengembalikan pesanan yang belum selesai atau dibatalkan.
func (s *PostgresPOSStore) ActiveOrders(ctx context.Context) ([]*model.OrderRecord, error) {
	return s.loadRecords(ctx, `o.status NOT IN ('selesai', 'dibatalkan')`)
}

// OrdersByDate mengembalikan seluruh pesanan pada tanggal (YYYY-MM-DD, WIB).
func (s *PostgresPOSStore) OrdersByDate(ctx context.Context, tanggal string) ([]*model.OrderRecord, error) {
	return s.loadRecords(ctx, `o.tanggal = $1::date`, tanggal)
}

// FindOrder mengambil satu pesanan lengkap. Mengembalikan (nil, nil) bila tidak ada.
func (s *PostgresPOSStore) FindOrder(ctx context.Context, orderID int64) (*model.OrderRecord, error) {
	recs, err := s.loadRecords(ctx, `o.id = $1`, orderID)
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 {
		return nil, nil
	}
	return recs[0], nil
}

// UpdateItemStatus mengubah status satu item dan mengembalikan pesanan induknya.
func (s *PostgresPOSStore) UpdateItemStatus(ctx context.Context, itemID int64, status string, at time.Time) (*model.OrderRecord, bool, error) {
	pool := s.pool()
	if pool == nil {
		return nil, false, ErrDatabaseUnavailable
	}

	var orderID int64
	var err error
	switch status {
	case model.OrderItemStatusDiproses:
		err = pool.QueryRow(ctx,
			`UPDATE order_items SET status = $2, mulai_pada = COALESCE(mulai_pada, $3) WHERE id = $1 RETURNING order_id`,
			itemID, status, at,
		).Scan(&orderID)
	case model.OrderItemStatusSiap:
		err = pool.QueryRow(ctx,
			`UPDATE order_items SET status = $2, siap_pada = $3 WHERE id = $1 RETURNING order_id`,
			itemID, status, at,
		).Scan(&orderID)
	default:
		return nil, false, fmt.Errorf("status item tidak didukung: %q", status)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("ubah status item: %w", err)
	}

	rec, err := s.FindOrder(ctx, orderID)
	if err != nil {
		return nil, false, err
	}
	return rec, rec != nil, nil
}

// UpdateOrderStatus mengubah status pesanan dan mencatatnya di order_status_logs.
func (s *PostgresPOSStore) UpdateOrderStatus(ctx context.Context, orderID int64, status string, at time.Time) (*model.OrderRecord, bool, error) {
	pool := s.pool()
	if pool == nil {
		return nil, false, ErrDatabaseUnavailable
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var prev string
	err = tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1 FOR UPDATE`, orderID).Scan(&prev)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("kunci pesanan: %w", err)
	}

	switch status {
	case model.OrderStatusSiap:
		_, err = tx.Exec(ctx, `UPDATE orders SET status = $2, siap_pada = $3 WHERE id = $1`, orderID, status, at)
	case model.OrderStatusSelesai:
		_, err = tx.Exec(ctx, `UPDATE orders SET status = $2, selesai_pada = $3 WHERE id = $1`, orderID, status, at)
	default:
		_, err = tx.Exec(ctx, `UPDATE orders SET status = $2 WHERE id = $1`, orderID, status)
	}
	if err != nil {
		return nil, false, fmt.Errorf("ubah status pesanan: %w", err)
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO order_status_logs (order_id, dari_status, ke_status, waktu) VALUES ($1, $2, $3, $4)`,
		orderID, prev, status, at,
	)
	if err != nil {
		return nil, false, fmt.Errorf("catat log status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit transaksi: %w", err)
	}

	rec, err := s.FindOrder(ctx, orderID)
	if err != nil {
		return nil, false, err
	}
	return rec, rec != nil, nil
}

// RefundOrder membatalkan pesanan yang sudah dibayar dan menandai pembayarannya
// sebagai refund. Hanya berlaku bila semua item masih antri (belum diproses KDS).
func (s *PostgresPOSStore) RefundOrder(ctx context.Context, orderID int64, alasan string, userID int64, at time.Time) (*model.OrderRecord, bool, error) {
	pool := s.pool()
	if pool == nil {
		return nil, false, ErrDatabaseUnavailable
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var prev string
	err = tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1 FOR UPDATE`, orderID).Scan(&prev)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("kunci pesanan: %w", err)
	}
	if prev != model.OrderStatusDibayar {
		return nil, false, nil
	}

	var belumSiap int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM order_items
		WHERE order_id = $1
		  AND (status <> 'antri' OR mulai_pada IS NOT NULL OR siap_pada IS NOT NULL)`,
		orderID,
	).Scan(&belumSiap)
	if err != nil {
		return nil, false, fmt.Errorf("cek status item: %w", err)
	}
	if belumSiap > 0 {
		return nil, false, nil
	}

	var adaItem int
	err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM order_items WHERE order_id = $1`, orderID).Scan(&adaItem)
	if err != nil {
		return nil, false, fmt.Errorf("cek item pesanan: %w", err)
	}
	if adaItem == 0 {
		return nil, false, nil
	}

	tag, err := tx.Exec(ctx, `
		UPDATE orders SET status = $2 WHERE id = $1 AND status = $3`,
		orderID, model.OrderStatusDibatalkan, model.OrderStatusDibayar,
	)
	if err != nil {
		return nil, false, fmt.Errorf("batalkan pesanan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, false, nil
	}

	tag, err = tx.Exec(ctx, `
		UPDATE payments SET status = $2 WHERE order_id = $1 AND status = $3`,
		orderID, model.PaymentStatusRefund, model.PaymentStatusLunas,
	)
	if err != nil {
		return nil, false, fmt.Errorf("tandai refund: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, false, nil
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO order_status_logs (order_id, dari_status, ke_status, user_id, alasan, waktu) VALUES ($1, $2, $3, $4, $5, $6)`,
		orderID, prev, model.OrderStatusDibatalkan, userID, alasan, at,
	)
	if err != nil {
		return nil, false, fmt.Errorf("catat log refund: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit transaksi: %w", err)
	}

	rec, err := s.FindOrder(ctx, orderID)
	if err != nil {
		return nil, false, err
	}
	return rec, rec != nil, nil
}

// ItemStation mengembalikan stasiun penyiapan sebuah item pesanan.
func (s *PostgresPOSStore) ItemStation(ctx context.Context, itemID int64) (string, bool, error) {
	pool := s.pool()
	if pool == nil {
		return "", false, ErrDatabaseUnavailable
	}
	var station string
	err := pool.QueryRow(ctx, `SELECT station FROM order_items WHERE id = $1`, itemID).Scan(&station)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("query stasiun item: %w", err)
	}
	return station, true, nil
}

// loadRecords memuat pesanan beserta item, opsi, dan pembayarannya.
// where hanya berisi klausa tetap dari kode ini (alias tabel orders = o);
// nilai selalu lewat parameter.
func (s *PostgresPOSStore) loadRecords(ctx context.Context, where string, args ...any) ([]*model.OrderRecord, error) {
	recs := []*model.OrderRecord{}
	byOrder := map[int64]*model.OrderRecord{}

	err := s.each(ctx, `
		SELECT o.id, o.tanggal, o.nomor_urut, o.nomor_label, o.tipe, o.table_id, o.kasir_id,
		       o.nama_pelanggan, o.status, o.subtotal, o.pajak, o.diskon, o.total, o.catatan,
		       o.dibuat_pada, o.dibayar_pada, o.siap_pada, o.selesai_pada
		FROM orders o
		WHERE `+where+`
		ORDER BY o.dibuat_pada, o.id`, args, func(rows pgx.Rows) error {
		var o model.Order
		if err := rows.Scan(
			&o.ID, &o.Tanggal, &o.NomorUrut, &o.NomorLabel, &o.Tipe, &o.TableID, &o.KasirID,
			&o.NamaPelanggan, &o.Status, &o.Subtotal, &o.Pajak, &o.Diskon, &o.Total, &o.Catatan,
			&o.DibuatPada, &o.DibayarPada, &o.SiapPada, &o.SelesaiPada,
		); err != nil {
			return err
		}
		rec := &model.OrderRecord{Order: &o, Lines: []model.OrderLine{}}
		byOrder[o.ID] = rec
		recs = append(recs, rec)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query pesanan: %w", err)
	}
	if len(recs) == 0 {
		return recs, nil
	}

	type lineRef struct {
		rec   *model.OrderRecord
		index int
	}
	lineByItem := map[int64]lineRef{}

	err = s.each(ctx, `
		SELECT i.id, i.order_id, i.menu_item_id, i.nama_snapshot, i.harga_snapshot, i.qty,
		       i.catatan, i.station, i.status, i.mulai_pada, i.siap_pada
		FROM order_items i
		JOIN orders o ON o.id = i.order_id
		WHERE `+where+`
		ORDER BY i.id`, args, func(rows pgx.Rows) error {
		var item model.OrderItem
		if err := rows.Scan(
			&item.ID, &item.OrderID, &item.MenuItemID, &item.NamaSnapshot, &item.HargaSnapshot, &item.Qty,
			&item.Catatan, &item.Station, &item.Status, &item.MulaiPada, &item.SiapPada,
		); err != nil {
			return err
		}
		rec, ok := byOrder[item.OrderID]
		if !ok {
			return nil
		}
		rec.Lines = append(rec.Lines, model.OrderLine{Item: &item, Options: []*model.OrderItemOption{}})
		lineByItem[item.ID] = lineRef{rec: rec, index: len(rec.Lines) - 1}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query item pesanan: %w", err)
	}

	err = s.each(ctx, `
		SELECT x.id, x.order_item_id, x.option_id, x.nama_snapshot, x.tambahan_snapshot
		FROM order_item_options x
		JOIN order_items i ON i.id = x.order_item_id
		JOIN orders o ON o.id = i.order_id
		WHERE `+where+`
		ORDER BY x.id`, args, func(rows pgx.Rows) error {
		var option model.OrderItemOption
		if err := rows.Scan(&option.ID, &option.OrderItemID, &option.OptionID, &option.NamaSnapshot, &option.TambahanSnapshot); err != nil {
			return err
		}
		ref, ok := lineByItem[option.OrderItemID]
		if !ok {
			return nil
		}
		ref.rec.Lines[ref.index].Options = append(ref.rec.Lines[ref.index].Options, &option)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query opsi pesanan: %w", err)
	}

	err = s.each(ctx, `
		SELECT p.id, p.order_id, p.metode, p.jumlah, p.diterima, p.kembalian, p.status, p.referensi, p.dibayar_pada
		FROM payments p
		JOIN orders o ON o.id = p.order_id
		WHERE `+where+`
		ORDER BY p.id`, args, func(rows pgx.Rows) error {
		var p model.Payment
		if err := rows.Scan(&p.ID, &p.OrderID, &p.Metode, &p.Jumlah, &p.Diterima, &p.Kembalian, &p.Status, &p.Referensi, &p.DibayarPada); err != nil {
			return err
		}
		if rec, ok := byOrder[p.OrderID]; ok {
			rec.Payment = &p
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query pembayaran: %w", err)
	}

	return recs, nil
}
