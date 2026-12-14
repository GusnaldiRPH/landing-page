package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"landing-page-pkl/internal/database"
	"landing-page-pkl/internal/model"
)

var (
	// ErrUserNotFound dikembalikan bila id tidak ada di database.
	ErrUserNotFound = errors.New("user tidak ditemukan")

	// ErrDatabaseUnavailable dikembalikan bila DATABASE_URL belum dikonfigurasi.
	ErrDatabaseUnavailable = errors.New("database belum dikonfigurasi")
)

// UserRepository menyediakan akses data staf pada tabel users.
type UserRepository struct {
	db *database.DB
}

// NewUserRepository membuat repository user dengan pool database opsional.
func NewUserRepository(db *database.DB) *UserRepository {
	return &UserRepository{db: db}
}

// ListActive mengambil seluruh staf aktif. Dipakai autentikasi PIN: karena PIN
// disimpan sebagai hash bcrypt (tidak bisa dicari lewat WHERE), verifikasi
// dilakukan dengan membandingkan PIN ke tiap baris.
func (r *UserRepository) ListActive(ctx context.Context) ([]*model.User, error) {
	if r == nil || r.db == nil || r.db.Pool() == nil {
		return nil, ErrDatabaseUnavailable
	}

	rows, err := r.db.Pool().Query(ctx, `SELECT id, nama, username, pin_hash, role, aktif FROM users WHERE aktif = TRUE ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		var user model.User
		if err := rows.Scan(&user.ID, &user.Nama, &user.Username, &user.PinHash, &user.Role, &user.Aktif); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, &user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi user: %w", err)
	}
	return users, nil
}

// FindByID mencari user berdasarkan id.
func (r *UserRepository) FindByID(ctx context.Context, id int64) (*model.User, error) {
	return r.findOne(ctx, `SELECT id, nama, username, pin_hash, role, aktif FROM users WHERE id = $1`, id)
}

func (r *UserRepository) findOne(ctx context.Context, query string, arg any) (*model.User, error) {
	if r == nil || r.db == nil || r.db.Pool() == nil {
		return nil, ErrDatabaseUnavailable
	}

	var user model.User
	err := r.db.Pool().QueryRow(ctx, query, arg).Scan(
		&user.ID,
		&user.Nama,
		&user.Username,
		&user.PinHash,
		&user.Role,
		&user.Aktif,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}
	return &user, nil
}
