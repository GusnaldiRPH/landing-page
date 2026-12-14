-- 002_seed.sql
-- Data awal untuk pengembangan: akun admin, kategori, menu, dan opsi.
-- Jalankan setelah 001_init.sql.

BEGIN;

-- Hash bcrypt di bawah berasal dari string acak yang tidak disimpan di repo.
-- Ganti dengan hash password Anda sendiri sebelum login (lihat README).
INSERT INTO users (nama, username, password_hash, role, aktif)
VALUES (
    'Admin Kedai',
    'admin',
    '$2a$10$sODMyOejngvYMY5BRVRnMeVN7jkHKvtDF5VkEnrOa0qCvZRNxD89W',
    'admin',
    TRUE
)
ON CONFLICT (username) DO NOTHING;

INSERT INTO categories (nama, urutan)
VALUES
    ('Kopi', 1),
    ('Camilan', 2)
ON CONFLICT (nama) DO NOTHING;

INSERT INTO menu_items (category_id, nama, deskripsi, harga, station, tersedia, aktif, gambar_url)
SELECT c.id, v.nama, v.deskripsi, v.harga, v.station, TRUE, TRUE, v.gambar_url
FROM (
    VALUES
        ('Kopi', 'Kopi Susu Kampung', 'Espresso house blend, susu segar, dan gula aren pilihan dari lereng Menoreh.', 22000::BIGINT, 'bar', '/static/img/MenuItem/kopsu.jpg'),
        ('Kopi', 'Tubruk Rempah', 'Kopi robusta diseduh tradisional dengan sentuhan kayu manis dan cengkih.', 18000::BIGINT, 'bar', '/static/img/MenuItem/Tubruk Rempah.jpg'),
        ('Kopi', 'Kopi Saring Lereng', 'Biji arabika pilihan, diseduh manual untuk rasa bersih, manis, dan berkarakter.', 25000::BIGINT, 'bar', '/static/img/MenuItem/Kopi Saring Lereng.jpg'),
        ('Camilan', 'Pisang Goreng Kampung', 'Pisang kepok hangat dengan taburan kelapa sangrai dan gula semut.', 20000::BIGINT, 'dapur', '/static/img/MenuItem/pisang goreng.jpg')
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
WHERE m.nama IN ('Kopi Susu Kampung', 'Tubruk Rempah', 'Kopi Saring Lereng')
ON CONFLICT (menu_item_id, option_group_id) DO NOTHING;

COMMIT;
