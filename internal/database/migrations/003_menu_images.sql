-- 003_menu_images.sql
-- Menyimpan foto menu langsung di database (bukan path folder statis).
-- Jalankan setelah 001_init.sql dan 002_seed.sql.

BEGIN;

CREATE TABLE menu_images (
    menu_item_id BIGINT PRIMARY KEY REFERENCES menu_items (id) ON DELETE CASCADE,
    mime TEXT NOT NULL,
    data BYTEA NOT NULL,
    diubah_pada TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
