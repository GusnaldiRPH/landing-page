package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB membungkus pool koneksi PostgreSQL.
type DB struct {
	pool *pgxpool.Pool
}

// Open membuat pool koneksi dari DATABASE_URL. Bila URL kosong, Open
// mengembalikan (nil, nil) agar halaman publik tetap bisa berjalan tanpa database.
func Open(ctx context.Context, databaseURL string) (*DB, error) {
	if databaseURL == "" {
		return nil, nil
	}

	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL tidak valid: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute
	// Pooler Supabase (port 6543, transaction mode) tidak mendukung prepared
	// statement, jadi pakai simple protocol.
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat pool database: %w", err)
	}

	return &DB{pool: pool}, nil
}

// Close menutup pool koneksi bila ada.
func (db *DB) Close() {
	if db != nil && db.pool != nil {
		db.pool.Close()
	}
}

// Ping memeriksa koneksi ke database. Dipakai oleh endpoint /healthz.
func (db *DB) Ping(ctx context.Context) error {
	if db == nil || db.pool == nil {
		return fmt.Errorf("database belum dikonfigurasi")
	}
	return db.pool.Ping(ctx)
}

// Pool mengembalikan pool pgx untuk dipakai lapisan repository.
func (db *DB) Pool() *pgxpool.Pool {
	if db == nil {
		return nil
	}
	return db.pool
}