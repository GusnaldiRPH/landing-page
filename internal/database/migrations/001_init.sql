-- 001_init.sql
-- Skema awal sistem pemesanan Kedai Rimbun.
-- Jalankan pada database PostgreSQL kosong sebelum 002_seed.sql.

BEGIN;

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    nama TEXT NOT NULL,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'kasir', 'barista', 'koki')),
    aktif BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    nama TEXT NOT NULL UNIQUE,
    urutan INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE menu_items (
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
    nama TEXT NOT NULL,
    deskripsi TEXT NOT NULL DEFAULT '',
    harga BIGINT NOT NULL CHECK (harga >= 0),
    station TEXT NOT NULL CHECK (station IN ('bar', 'dapur')),
    tersedia BOOLEAN NOT NULL DEFAULT TRUE,
    aktif BOOLEAN NOT NULL DEFAULT TRUE,
    gambar_url TEXT NOT NULL DEFAULT ''
);

CREATE TABLE option_groups (
    id BIGSERIAL PRIMARY KEY,
    nama TEXT NOT NULL UNIQUE,
    wajib BOOLEAN NOT NULL DEFAULT FALSE,
    maks_pilih INTEGER NOT NULL DEFAULT 1 CHECK (maks_pilih >= 1)
);

CREATE TABLE options (
    id BIGSERIAL PRIMARY KEY,
    group_id BIGINT NOT NULL REFERENCES option_groups (id) ON DELETE CASCADE,
    nama TEXT NOT NULL,
    tambahan_harga BIGINT NOT NULL DEFAULT 0 CHECK (tambahan_harga >= 0),
    UNIQUE (group_id, nama)
);

CREATE TABLE menu_item_option_groups (
    menu_item_id BIGINT NOT NULL REFERENCES menu_items (id) ON DELETE CASCADE,
    option_group_id BIGINT NOT NULL REFERENCES option_groups (id) ON DELETE CASCADE,
    PRIMARY KEY (menu_item_id, option_group_id)
);

CREATE TABLE dining_tables (
    id BIGSERIAL PRIMARY KEY,
    nomor TEXT NOT NULL UNIQUE,
    kapasitas INTEGER NOT NULL DEFAULT 1 CHECK (kapasitas > 0)
);

CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    tanggal DATE NOT NULL DEFAULT CURRENT_DATE,
    nomor_urut INTEGER NOT NULL CHECK (nomor_urut > 0),
    nomor_label TEXT NOT NULL,
    tipe TEXT NOT NULL CHECK (tipe IN ('dine_in', 'take_away')),
    table_id BIGINT REFERENCES dining_tables (id) ON DELETE SET NULL,
    kasir_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    nama_pelanggan TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'menunggu_pembayaran'
        CHECK (status IN ('menunggu_pembayaran', 'dibayar', 'diproses', 'siap', 'selesai', 'dibatalkan')),
    subtotal BIGINT NOT NULL DEFAULT 0 CHECK (subtotal >= 0),
    pajak BIGINT NOT NULL DEFAULT 0 CHECK (pajak >= 0),
    diskon BIGINT NOT NULL DEFAULT 0 CHECK (diskon >= 0),
    total BIGINT NOT NULL DEFAULT 0 CHECK (total >= 0),
    catatan TEXT NOT NULL DEFAULT '',
    dibuat_pada TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    dibayar_pada TIMESTAMPTZ,
    siap_pada TIMESTAMPTZ,
    selesai_pada TIMESTAMPTZ,
    UNIQUE (tanggal, nomor_urut)
);

CREATE TABLE order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    menu_item_id BIGINT NOT NULL REFERENCES menu_items (id) ON DELETE RESTRICT,
    nama_snapshot TEXT NOT NULL,
    harga_snapshot BIGINT NOT NULL CHECK (harga_snapshot >= 0),
    qty INTEGER NOT NULL CHECK (qty > 0),
    catatan TEXT NOT NULL DEFAULT '',
    station TEXT NOT NULL CHECK (station IN ('bar', 'dapur')),
    status TEXT NOT NULL DEFAULT 'antri' CHECK (status IN ('antri', 'diproses', 'siap')),
    mulai_pada TIMESTAMPTZ,
    siap_pada TIMESTAMPTZ
);

CREATE TABLE order_item_options (
    id BIGSERIAL PRIMARY KEY,
    order_item_id BIGINT NOT NULL REFERENCES order_items (id) ON DELETE CASCADE,
    option_id BIGINT NOT NULL REFERENCES options (id) ON DELETE RESTRICT,
    nama_snapshot TEXT NOT NULL,
    tambahan_snapshot BIGINT NOT NULL DEFAULT 0 CHECK (tambahan_snapshot >= 0)
);

CREATE TABLE payments (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    metode TEXT NOT NULL CHECK (metode IN ('tunai', 'qris', 'ewallet', 'transfer')),
    jumlah BIGINT NOT NULL CHECK (jumlah >= 0),
    diterima BIGINT NOT NULL DEFAULT 0 CHECK (diterima >= 0),
    kembalian BIGINT NOT NULL DEFAULT 0 CHECK (kembalian >= 0),
    status TEXT NOT NULL DEFAULT 'menunggu' CHECK (status IN ('menunggu', 'lunas', 'gagal', 'refund')),
    referensi TEXT NOT NULL DEFAULT '',
    dibayar_pada TIMESTAMPTZ
);

CREATE TABLE order_status_logs (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    dari_status TEXT CHECK (
        dari_status IS NULL OR dari_status IN ('menunggu_pembayaran', 'dibayar', 'diproses', 'siap', 'selesai', 'dibatalkan')
    ),
    ke_status TEXT NOT NULL CHECK (
        ke_status IN ('menunggu_pembayaran', 'dibayar', 'diproses', 'siap', 'selesai', 'dibatalkan')
    ),
    user_id BIGINT REFERENCES users (id) ON DELETE SET NULL,
    alasan TEXT NOT NULL DEFAULT '',
    waktu TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE daily_counters (
    tanggal DATE PRIMARY KEY,
    terakhir INTEGER NOT NULL DEFAULT 0 CHECK (terakhir >= 0)
);

CREATE INDEX idx_menu_items_category_id ON menu_items (category_id);
CREATE INDEX idx_options_group_id ON options (group_id);
CREATE INDEX idx_menu_item_option_groups_group_id ON menu_item_option_groups (option_group_id);
CREATE INDEX idx_orders_tanggal ON orders (tanggal);
CREATE INDEX idx_orders_status ON orders (status);
CREATE INDEX idx_orders_kasir_id ON orders (kasir_id);
CREATE INDEX idx_order_items_order_id ON order_items (order_id);
CREATE INDEX idx_order_items_station_status ON order_items (station, status);
CREATE INDEX idx_order_item_options_order_item_id ON order_item_options (order_item_id);
CREATE INDEX idx_payments_order_id ON payments (order_id);
CREATE INDEX idx_order_status_logs_order_id ON order_status_logs (order_id);

-- Mengambil nomor urut berikutnya untuk sebuah tanggal.
-- INSERT ... ON CONFLICT DO UPDATE bersifat atomik, sehingga dua kasir yang
-- menyimpan bersamaan tidak akan mendapat nomor yang sama.
--
-- Pemakaian: SELECT next_daily_number(CURRENT_DATE);
CREATE OR REPLACE FUNCTION next_daily_number(p_tanggal DATE)
RETURNS INTEGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_nomor INTEGER;
BEGIN
    INSERT INTO daily_counters (tanggal, terakhir)
    VALUES (p_tanggal, 1)
    ON CONFLICT (tanggal)
    DO UPDATE SET terakhir = daily_counters.terakhir + 1
    RETURNING terakhir INTO v_nomor;

    RETURN v_nomor;
END;
$$;

COMMIT;
