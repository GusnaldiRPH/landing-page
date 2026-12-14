-- 002_seed.sql
-- Data awal untuk pengembangan: akun admin, kategori, menu, dan opsi.
-- Jalankan setelah 001_init.sql.

BEGIN;

-- Hash bcrypt di bawah adalah hash dari PIN demo (111111, 222222, 333333, 444444).
-- Untuk produksi, ganti PIN lewat aplikasi/admin; jangan pakai PIN demo ini.
INSERT INTO users (nama, username, pin_hash, role, aktif)
VALUES
    ('Admin Kedai', 'admin', '$2a$10$5aEK.5Vw3D2tfT/eyFQmsuFLsU2nkBwdtG9Uu.G5N5vTVWSr4RdbS', 'admin', TRUE),
    ('Naya', 'naya', '$2a$10$xNfOnas877OJPGC1EKMucuqIhpy.upSjkskigsHKD/0XlVjPdBDgG', 'kasir', TRUE),
    ('Bagas', 'bagas', '$2a$10$wJFlmyBzOByniGnGryXFZeomXV5i1ec.F.Er6V7YbnAkavSJE4Q2e', 'barista', TRUE),
    ('Sari', 'sari', '$2a$10$UmkuHqJAp1X5ofiCNiHXgO46ZSEfuuODnMM5kHFmgtbAnkNspfeJq', 'koki', TRUE)
ON CONFLICT (username) DO NOTHING;

INSERT INTO categories (nama, urutan)
VALUES
    ('Kopi', 1),
    ('Non-Kopi', 2),
    ('Camilan', 3)
ON CONFLICT (nama) DO NOTHING;

INSERT INTO menu_items (category_id, nama, deskripsi, harga, station, tersedia, aktif, gambar_url)
SELECT c.id, v.nama, v.deskripsi, v.harga, v.station, TRUE, TRUE, v.gambar_url
FROM (
    VALUES
        ('Kopi', 'Kopi Susu Aren', 'Espresso, susu, gula aren.', 18000::BIGINT, 'bar', '/static/img/MenuItem/kopi-susu-aren.png'),
        ('Kopi', 'Americano', 'Espresso, air mineral.', 22000::BIGINT, 'bar', '/static/img/MenuItem/americano.png'),
        ('Kopi', 'Pandan Latte', 'Espresso, susu, pandan.', 25000::BIGINT, 'bar', '/static/img/MenuItem/pandan-latte.png'),
        ('Kopi', 'Kopi Kelapa', 'Espresso, kelapa muda.', 29000::BIGINT, 'bar', '/static/img/MenuItem/kopi-kelapa.png'),
        ('Non-Kopi', 'Matcha Susu', 'Matcha, susu segar.', 32000::BIGINT, 'bar', '/static/img/MenuItem/matcha-susu.png'),
        ('Non-Kopi', 'Cokelat Dingin', 'Cokelat, susu segar.', 29000::BIGINT, 'bar', '/static/img/MenuItem/cokelat-dingin.png'),
        ('Camilan', 'Roti Bakar Srikaya', 'Roti, srikaya, mentega.', 30000::BIGINT, 'dapur', '/static/img/MenuItem/roti-bakar-srikaya.png'),
        ('Camilan', 'Pisang Kayu Manis', 'Pisang, kayu manis.', 20000::BIGINT, 'dapur', '/static/img/MenuItem/pisang-kayu-manis.png')
) AS v(category_nama, nama, deskripsi, harga, station, gambar_url)
JOIN categories c ON c.nama = v.category_nama
WHERE NOT EXISTS (
    SELECT 1 FROM menu_items m WHERE m.nama = v.nama
);

INSERT INTO option_groups (nama, wajib, maks_pilih)
VALUES
    ('Gula', TRUE, 1),
    ('Susu', FALSE, 1)
ON CONFLICT (nama) DO NOTHING;

INSERT INTO options (group_id, nama, tambahan_harga)
SELECT g.id, v.nama, v.tambahan_harga
FROM (
    VALUES
        ('Gula', 'Tanpa Gula', 0::BIGINT),
        ('Gula', 'Kurang Manis', 0::BIGINT),
        ('Gula', 'Normal', 0::BIGINT),
        ('Gula', 'Manis', 0::BIGINT),
        ('Susu', 'Susu Segar', 0::BIGINT),
        ('Susu', 'Susu Oat', 5000::BIGINT),
        ('Susu', 'Susu Almond', 5000::BIGINT),
        ('Susu', 'Tanpa Susu', 0::BIGINT)
) AS v(group_nama, nama, tambahan_harga)
JOIN option_groups g ON g.nama = v.group_nama
ON CONFLICT (group_id, nama) DO NOTHING;

-- Menu kopi bisa memilih tingkat gula dan jenis susu.
INSERT INTO menu_item_option_groups (menu_item_id, option_group_id)
SELECT m.id, g.id
FROM menu_items m
JOIN option_groups g ON g.nama IN ('Gula', 'Susu')
WHERE m.nama IN ('Kopi Susu Aren', 'Americano', 'Pandan Latte', 'Kopi Kelapa')
ON CONFLICT (menu_item_id, option_group_id) DO NOTHING;

-- Menu non-kopi hanya memilih jenis susu.
INSERT INTO menu_item_option_groups (menu_item_id, option_group_id)
SELECT m.id, g.id
FROM menu_items m
JOIN option_groups g ON g.nama = 'Susu'
WHERE m.nama IN ('Matcha Susu', 'Cokelat Dingin')
ON CONFLICT (menu_item_id, option_group_id) DO NOTHING;

COMMIT;
