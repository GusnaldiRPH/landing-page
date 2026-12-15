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

// FindUser adalah alias FindByID untuk kebutuhan dashboard admin.
func (r *UserRepository) FindUser(ctx context.Context, id int64) (*model.User, error) {
	return r.FindByID(ctx, id)
}

// ListUsers mengambil seluruh staf, aktif maupun nonaktif.
func (r *UserRepository) ListUsers(ctx context.Context) ([]*model.User, error) {
	if r == nil || r.db == nil || r.db.Pool() == nil {
		return nil, ErrDatabaseUnavailable
	}

	rows, err := r.db.Pool().Query(ctx, `SELECT id, nama, username, pin_hash, role, aktif FROM users ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}
	defer rows.Close()

	users := make([]*model.User, 0)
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

// CreateUser menambahkan akun staf baru.
func (r *UserRepository) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {
	if r == nil || r.db == nil || r.db.Pool() == nil {
		return nil, ErrDatabaseUnavailable
	}
	err := r.db.Pool().QueryRow(ctx, `
		INSERT INTO users (nama, username, pin_hash, role, aktif)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		user.Nama, user.Username, user.PinHash, user.Role, user.Aktif,
	).Scan(&user.ID)
	if err != nil {
		return nil, fmt.Errorf("simpan user: %w", mapPGError(err))
	}
	return user, nil
}

// UpdateUser mengubah data staf (tanpa PIN).
func (r *UserRepository) UpdateUser(ctx context.Context, user *model.User) (*model.User, error) {
	if r == nil || r.db == nil || r.db.Pool() == nil {
		return nil, ErrDatabaseUnavailable
	}
	err := r.db.Pool().QueryRow(ctx, `
		UPDATE users SET nama = $2, username = $3, role = $4, aktif = $5
		WHERE id = $1
		RETURNING id`,
		user.ID, user.Nama, user.Username, user.Role, user.Aktif,
	).Scan(&user.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("ubah user: %w", mapPGError(err))
	}
	return user, nil
}

// UpdateUserPIN mengganti hash PIN staf.
func (r *UserRepository) UpdateUserPIN(ctx context.Context, id int64, pinHash string) error {
	if r == nil || r.db == nil || r.db.Pool() == nil {
		return ErrDatabaseUnavailable
	}
	tag, err := r.db.Pool().Exec(ctx, `UPDATE users SET pin_hash = $2 WHERE id = $1`, id, pinHash)
	if err != nil {
		return fmt.Errorf("ubah PIN: %w", mapPGError(err))
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CountActiveAdmins menghitung admin yang masih aktif.
func (r *UserRepository) CountActiveAdmins(ctx context.Context) (int, error) {
	if r == nil || r.db == nil || r.db.Pool() == nil {
		return 0, ErrDatabaseUnavailable
	}
	var count int
	if err := r.db.Pool().QueryRow(ctx,
		`SELECT COUNT(*) FROM users WHERE role = 'admin' AND aktif = TRUE`,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("hitung admin aktif: %w", err)
	}
	return count, nil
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
