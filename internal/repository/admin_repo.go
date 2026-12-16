package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"landing-page-pkl/internal/database"
	"landing-page-pkl/internal/model"
)

// PostgresAdminStore menyimpan operasi dashboard admin di PostgreSQL.
type PostgresAdminStore struct {
	db  *database.DB
	pos *PostgresPOSStore
}

// NewPostgresAdminStore membuat store admin dengan pool database yang diberikan.
func NewPostgresAdminStore(db *database.DB) *PostgresAdminStore {
	return &PostgresAdminStore{db: db, pos: NewPostgresPOSStore(db)}
}

// mapPGError memetakan pelanggaran constraint PostgreSQL ke error repository.
func mapPGError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return fmt.Errorf("%w: %s", ErrDuplicate, pgErr.ConstraintName)
		case "23503":
			return fmt.Errorf("%w: %s", ErrInUse, pgErr.ConstraintName)
		}
	}
	return err
}

// AdminMenu mengembalikan seluruh menu termasuk yang nonaktif.
func (s *PostgresAdminStore) AdminMenu(ctx context.Context) (model.MenuData, error) {
	return s.pos.menu(ctx, false)
}

// CreateCategory menambahkan kategori baru.
func (s *PostgresAdminStore) CreateCategory(ctx context.Context, nama string, urutan int) (model.Category, error) {
	pool := s.db.Pool()
	if pool == nil {
		return model.Category{}, ErrDatabaseUnavailable
	}
	category := model.Category{Nama: nama, Urutan: urutan}
	err := pool.QueryRow(ctx,
		`INSERT INTO categories (nama, urutan) VALUES ($1, $2) RETURNING id`,
		nama, urutan,
	).Scan(&category.ID)
	if err != nil {
		return model.Category{}, fmt.Errorf("simpan kategori: %w", mapPGError(err))
	}
	return category, nil
}

// UpdateCategory mengubah nama dan urutan kategori.
func (s *PostgresAdminStore) UpdateCategory(ctx context.Context, id int64, nama string, urutan int) (model.Category, error) {
	pool := s.db.Pool()
	if pool == nil {
		return model.Category{}, ErrDatabaseUnavailable
	}
	category := model.Category{ID: id, Nama: nama, Urutan: urutan}
	err := pool.QueryRow(ctx,
		`UPDATE categories SET nama = $2, urutan = $3 WHERE id = $1 RETURNING id`,
		id, nama, urutan,
	).Scan(&category.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Category{}, ErrNotFound
	}
	if err != nil {
		return model.Category{}, fmt.Errorf("ubah kategori: %w", mapPGError(err))
	}
	return category, nil
}

// DeleteCategory menghapus kategori yang belum dipakai menu.
func (s *PostgresAdminStore) DeleteCategory(ctx context.Context, id int64) error {
	pool := s.db.Pool()
	if pool == nil {
		return ErrDatabaseUnavailable
	}
	tag, err := pool.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("hapus kategori: %w", mapPGError(err))
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateMenuItem menyimpan menu baru.
func (s *PostgresAdminStore) CreateMenuItem(ctx context.Context, item model.MenuItem) (model.MenuItem, error) {
	pool := s.db.Pool()
	if pool == nil {
		return model.MenuItem{}, ErrDatabaseUnavailable
	}
	err := pool.QueryRow(ctx, `
		INSERT INTO menu_items (category_id, nama, deskripsi, harga, station, tersedia, aktif, gambar_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		item.CategoryID, item.Nama, item.Deskripsi, item.Harga, item.Station,
		item.Tersedia, item.Aktif, item.GambarURL,
	).Scan(&item.ID)
	if err != nil {
		return model.MenuItem{}, fmt.Errorf("simpan menu: %w", mapPGError(err))
	}
	return item, nil
}

// UpdateMenuItem mengubah data menu.
func (s *PostgresAdminStore) UpdateMenuItem(ctx context.Context, item model.MenuItem) (model.MenuItem, error) {
	pool := s.db.Pool()
	if pool == nil {
		return model.MenuItem{}, ErrDatabaseUnavailable
	}
	err := pool.QueryRow(ctx, `
		UPDATE menu_items
		SET category_id = $2, nama = $3, deskripsi = $4, harga = $5,
		    station = $6, tersedia = $7, aktif = $8, gambar_url = $9
		WHERE id = $1
		RETURNING id`,
		item.ID, item.CategoryID, item.Nama, item.Deskripsi, item.Harga,
		item.Station, item.Tersedia, item.Aktif, item.GambarURL,
	).Scan(&item.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.MenuItem{}, ErrNotFound
	}
	if err != nil {
		return model.MenuItem{}, fmt.Errorf("ubah menu: %w", mapPGError(err))
	}
	return item, nil
}

// SetMenuItemStatus mengubah status tersedia dan/atau aktif menu.
func (s *PostgresAdminStore) SetMenuItemStatus(ctx context.Context, id int64, tersedia, aktif *bool) error {
	pool := s.db.Pool()
	if pool == nil {
		return ErrDatabaseUnavailable
	}
	tag, err := pool.Exec(ctx,
		`UPDATE menu_items SET tersedia = COALESCE($2, tersedia), aktif = COALESCE($3, aktif) WHERE id = $1`,
		id, tersedia, aktif,
	)
	if err != nil {
		return fmt.Errorf("ubah status menu: %w", mapPGError(err))
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SaveMenuImage menyimpan atau mengganti foto menu.
func (s *PostgresAdminStore) SaveMenuImage(ctx context.Context, menuItemID int64, mime string, data []byte) error {
	return s.pos.SaveMenuImage(ctx, menuItemID, mime, data)
}

// DeleteMenuImage menghapus foto menu.
func (s *PostgresAdminStore) DeleteMenuImage(ctx context.Context, menuItemID int64) error {
	return s.pos.DeleteMenuImage(ctx, menuItemID)
}

// OrdersBetween memuat pesanan pada rentang tanggal (YYYY-MM-DD, WIB).
func (s *PostgresAdminStore) OrdersBetween(ctx context.Context, from, to string) ([]*model.OrderRecord, error) {
	return s.pos.loadRecords(ctx, `o.tanggal BETWEEN $1::date AND $2::date`, from, to)
}
