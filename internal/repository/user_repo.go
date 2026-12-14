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
	// ErrUserNotFound dikembalikan bila username atau id tidak ada di database.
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

// FindByUsername mencari user berdasarkan username.
func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	return r.findOne(ctx, `SELECT id, nama, username, password_hash, role, aktif FROM users WHERE username = $1`, username)
}

// FindByID mencari user berdasarkan id.
func (r *UserRepository) FindByID(ctx context.Context, id int64) (*model.User, error) {
	return r.findOne(ctx, `SELECT id, nama, username, password_hash, role, aktif FROM users WHERE id = $1`, id)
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
		&user.PasswordHash,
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
