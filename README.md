# Kedai Rimbun — Landing Page & Sistem Pemesanan

Landing page satu halaman untuk Kedai Rimbun, kedai kopi lokal di Yogyakarta. Repositori ini juga disiapkan untuk sistem pemesanan internal (kasir, bar, dapur, admin) yang dibangun bertahap dengan Go, Gin, dan PostgreSQL.

## Fitur Landing

- Hero dengan animasi masuk dan navigasi yang berubah saat halaman di-scroll.
- Menu editorial dengan modal detail dan preload gambar.
- Carousel ulasan dengan kontrol jeda dan dukungan `prefers-reduced-motion`.
- Section kontak berisi peta, alamat, jam buka, WhatsApp, email, dan ikon sosial.
- Layout responsif untuk mobile dan desktop.
- Template, CSS, JS, dan aset gambar di-embed ke dalam binary Go.

## Teknologi

- Go + [Gin](https://gin-gonic.com/) + `html/template` + `embed`
- PostgreSQL + [pgx v5](https://github.com/jackc/pgx) (`pgxpool`)
- bcrypt untuk hash PIN staf (autentikasi PIN 6 digit)
- Tailwind CSS v4 melalui CDN browser (tanpa build step npm)
- CSS kustom di `web/static/css/style.css`
- JavaScript vanilla di `web/static/js/app.js`

## Konfigurasi Environment

Salin `.env.example` menjadi `.env` bila ingin menyimpan nilai lokal. Saat start, aplikasi memuat `.env` otomatis (variabel environment yang sudah diset tidak ditimpa).

| Variabel | Bawaan | Keterangan |
| --- | --- | --- |
| `PORT` | `8080` | Port server lokal; Vercel mengisi otomatis. |
| `DATABASE_URL` | kosong | Koneksi PostgreSQL. Bila kosong (atau tidak terjangkau saat lokal), aplikasi memakai staf & menu demo in-memory. |
| `SESSION_SECRET` | nilai dev | Kunci penandatangan cookie sesi. Wajib diisi nilai acak di produksi. |
| `VERCEL` | kosong | Diisi otomatis oleh Vercel; memaksa mode release. |

Contoh PowerShell:

```powershell
$env:PORT="8080"
$env:DATABASE_URL="postgres://user:password@host:5432/nama_database"
$env:SESSION_SECRET="string-acak-panjang"
go run .
```

## Menjalankan

Prasyarat: Go 1.27.4 atau versi kompatibel.

```bash
go run .
```

Buka `http://localhost:8080`. Tanpa `DATABASE_URL` (atau bila DB lokal tak terjangkau), landing page tetap tampil, `/healthz` mengembalikan `ok`, dan layar staf memakai data demo in-memory sehingga `/login` → `/kasir` bisa langsung dicoba.

Setelah mengubah file di `web/`, restart server karena aset di-embed saat proses build/run.

## Autentikasi Staf

Halaman internal memakai akun staf di tabel `users` dan cookie sesi bertanda tangan. Login memakai PIN 6 digit.

- Buka `http://localhost:8080/login` untuk masuk.
- Setelah PIN benar, staf diarahkan sesuai peran: `kasir` ke `/kasir`, `barista` ke `/kds/bar`, `koki` ke `/kds/dapur`, dan `admin` ke `/admin`.
- Peran yang tersedia: `admin`, `kasir`, `barista`, dan `koki`.
- Cookie sesi `kedai_session` berlaku 8 jam, `HttpOnly`, `SameSite=Lax`, dan `Secure` di produksi.
- Form login/logout memakai token CSRF double-submit melalui cookie `kedai_csrf`.

Di produksi (`VERCEL` terisi), aplikasi berhenti saat start bila `SESSION_SECRET` masih default/placeholder atau kurang dari 32 karakter. Isi nilai acak panjang melalui Environment Variables Vercel.

Seed membuat empat staf demo dengan PIN `111111`, `222222`, `333333`, dan `444444`. Ganti PIN demo sebelum produksi (lihat bagian Akun Staf & PIN).

## Database dan Migrasi

Siapkan database PostgreSQL kosong (Supabase, Neon, atau lokal). Jalankan migrasi berurutan:

```powershell
psql $env:DATABASE_URL -f internal/database/migrations/001_init.sql
psql $env:DATABASE_URL -f internal/database/migrations/002_seed.sql
psql $env:DATABASE_URL -f internal/database/migrations/003_menu_images.sql
```

Di Supabase/Neon, buka SQL Editor lalu tempel isi `001_init.sql` terlebih dahulu, kemudian `002_seed.sql`, lalu `003_menu_images.sql`.

> Catatan: skema `users` kini memakai kolom `pin_hash` (bukan `password_hash`). Jika sebelumnya sudah pernah menjalankan migrasi versi lama, buat ulang database (drop tabel) lalu jalankan `001_init.sql` dan `002_seed.sql` kembali.

Migrasi membuat:

- Tabel `users`, `categories`, `menu_items`, `option_groups`, `options`, `menu_item_option_groups`, `dining_tables`, `orders`, `order_items`, `order_item_options`, `payments`, `order_status_logs`, `daily_counters`, dan `menu_images` (foto menu tersimpan sebagai byte di database).
- Indeks dan CHECK constraint untuk peran, stasiun, tipe pesanan, status, serta nilai uang.

Saat start dengan database tersedia, aplikasi menyalin foto seed dari `web/static/img/MenuItem` ke `menu_images` untuk menu yang belum punya foto database (idempoten). Foto yang diunggah lewat admin menggantikan path statis dan disajikan dari `/media/menu/:id`.
- Fungsi `next_daily_number(p_tanggal DATE)` yang memakai `INSERT ... ON CONFLICT DO UPDATE ... RETURNING` agar nomor urut harian tetap unik meskipun beberapa kasir menyimpan bersamaan.

Setelah database terhubung, `/healthz` mengembalikan `ok db=up`. Bila database dikonfigurasi tetapi tidak dapat dihubungi, endpoint mengembalikan HTTP 503 dengan pesan error. Di lokal, saat start aplikasi mengecek koneksi sekali; bila gagal, aplikasi memakai mode demo in-memory (di produksi tetap memakai database agar gangguan tidak diam-diam beralih ke akun demo).

## Akun Staf & PIN

Staf masuk lewat layar PIN 6 digit di `/login`. PIN disimpan sebagai hash bcrypt pada kolom `users.pin_hash`; tidak ada lagi kolom password. Setelah PIN cocok, staf diarahkan sesuai peran (`kasir` ke `/kasir`, `barista` ke `/kds/bar`, `koki` ke `/kds/dapur`, `admin` ke `/admin`).

Seed `002_seed.sql` membuat empat staf demo:

| PIN | Nama | Peran |
| --- | --- | --- |
| `111111` | Admin Kedai | admin |
| `222222` | Naya | kasir |
| `333333` | Bagas | barista |
| `444444` | Sari | koki |

> Tanpa `DATABASE_URL`, atau bila database lokal tidak dapat dihubungi saat start, aplikasi otomatis memakai staf demo in-memory (PIN sama seperti tabel di atas) agar layar kasir dan KDS bisa dicoba lokal. Saat database terhubung, aplikasi memakai tabel `users` sungguhan.

Ganti PIN demo sebelum dipakai di produksi. Untuk membuat hash PIN baru (jalankan dari root proyek):
```powershell
$tmp = ".\hashpin_tmp\main.go"
New-Item -ItemType Directory -Force -Path (Split-Path $tmp) | Out-Null
@'
package main

import (
    "fmt"
    "os"

    "landing-page-pkl/internal/service"
)

func main() {
    if len(os.Args) != 2 {
        fmt.Fprintln(os.Stderr, "pemakaian: go run .\\hashpin_tmp\\main.go <pin-6-digit>")
        os.Exit(1)
    }
    hash, err := service.HashPIN(os.Args[1])
    if err != nil {
        panic(err)
    }
    fmt.Println(hash)
}
'@ | Set-Content -Encoding ASCII $tmp
go run $tmp "222222"
Remove-Item -Recurse -Force (Split-Path $tmp)
```

Salin hash yang tercetak, lalu jalankan di SQL Editor/psql:

```sql
UPDATE users
SET pin_hash = '<hash-baru>'
WHERE username = 'naya';
```

Jangan pernah menyimpan PIN asli atau hash produksi di repo.

## Layar Kasir & KDS

Alur operasional saat ini:

1. Kasir masuk lewat PIN, membuka `/kasir`, memilih menu (opsional: pilih gula/susu), lalu menentukan **tipe pesanan**: *Makan di tempat* (`dine_in`, default) atau *Bawa pulang* (`take_away`).
2. Tombol **Kirim ke Barista** membuat pesanan dan **mencatat pembayaran lunas** sekaligus (tunai menghitung kembalian; QRIS dianggap lunas sebesar total).
3. Item otomatis masuk antrean KDS sesuai stasiun (`bar` atau `dapur`).
4. Barista/koki membuka `/kds/bar` atau `/kds/dapur`, menekan **Proses** lalu **Siap**. Saat semua item siap, status pesanan menjadi `siap`.
5. Kasir/admin dapat memantau pesanan aktif di `/kasir/pesanan` (polling otomatis) dan membuka `/kasir/riwayat` untuk melihat seluruh pesanan pada tanggal tertentu beserta ringkasan penjualan.
6. Kasir/admin dapat menandai pesanan `selesai` lewat API setelah pesanan `siap`.
7. Admin, kasir, barista, atau koki dapat melakukan **refund penuh** lewat tombol **Refund** di halaman pesanan kasir, layar KDS, atau tabel riwayat. Tombol membuka modal konfirmasi (bukan dialog bawaan browser) berisi ringkasan nomor pesanan dan kolom alasan wajib (maks 500 karakter), lalu memanggil API `POST /api/orders/:id/refund` dengan `{"alasan":"..."}`. Syarat: pesanan berstatus `dibayar`, pembayaran `lunas`, dan semua item masih `antri` (belum diproses KDS); alasan wajib diisi. Efeknya `orders.status` menjadi `dibatalkan`, `payments.status` menjadi `refund`, dan log status dicatat. Pesanan yang sudah direfund tidak dihitung sebagai penjualan.

Catatan tahap ini:

- Bila `DATABASE_URL` tersedia, menu dan pesanan disimpan di PostgreSQL. Tanpa database (atau saat DB lokal tidak terjangkau), aplikasi memakai store **in-memory** sehingga data hilang saat server restart.
- Data menu in-memory dan seed `002_seed.sql` sudah disamakan dengan mockup kasir.
- API JSON memakai sesi staf + token CSRF melalui header `X-CSRF-Token`.

Endpoint JSON (wajib login):

| Metode | Path | Peran |
| --- | --- | --- |
| GET | `/api/menu` | kasir, barista, koki, admin |
| POST | `/api/orders` | kasir, admin |
| GET | `/api/orders?scope=active\|history&date=YYYY-MM-DD` | kasir, admin |
| GET | `/api/kds?station=bar\|dapur` | barista, koki, admin |
| POST | `/api/kds/items/:id/status` | barista, koki, admin |
| POST | `/api/orders/:id/status` | kasir, admin |
| POST | `/api/orders/:id/refund` | admin, kasir, barista, koki |

## Dashboard Admin

Admin (`/admin`) kini memiliki empat halaman terpisah:

- `/admin` — ringkasan penjualan harian: total, jumlah pesanan, antrean, metode pembayaran, item terlaris, dan pesanan terbaru. Tanggal bisa diganti dan data hari ini diperbarui otomatis.
- `/admin/menu` — tambah/ubah menu dan kategori, filter pencarian/status, serta tombol cepat untuk menandai menu **Habis** atau **Nonaktif**. Menu nonaktif tidak muncul di layar kasir.
- `/admin/staf` — tambah/ubah staf, atur peran dan status aktif, reset PIN 6 digit, serta pencarian/filter peran.
- `/admin/laporan` — laporan rentang tanggal (preset hari ini/7/30 hari), grafik penjualan harian, rekap metode/status/item terlaris, dan unduh CSV.

Catatan:

- Perubahan harga menu hanya berlaku untuk pesanan baru karena item pesanan menyimpan snapshot harga.
- Staf nonaktif tidak bisa login. Admin aktif terakhir tidak dapat dinonaktifkan atau diturunkan perannya, dan akun sendiri tidak dapat mengubah peran atau menonaktifkan dirinya.
- Reset PIN tidak membatalkan sesi yang sudah aktif.
- Tanpa `DATABASE_URL`, perubahan menu/staf hanya tersimpan in-memory dan hilang saat server restart.

Endpoint admin (wajib login + peran `admin`):

| Metode | Path | Keterangan |
| --- | --- | --- |
| GET | `/api/admin/summary?date=YYYY-MM-DD` | Ringkasan penjualan satu hari |
| GET/POST | `/api/admin/menu` | Daftar seluruh menu / tambah menu |
| PATCH | `/api/admin/menu/:id` | Ubah menu |
| POST | `/api/admin/menu/:id/status` | Ubah status `tersedia`/`aktif` |
| POST | `/api/admin/menu/:id/image` | Unggah/ganti foto menu (multipart `gambar`, maks 2 MB) |
| DELETE | `/api/admin/menu/:id/image` | Hapus foto menu |
| GET/POST | `/api/admin/categories` | Daftar / tambah kategori |
| PATCH/DELETE | `/api/admin/categories/:id` | Ubah / hapus kategori |
| GET/POST | `/api/admin/users` | Daftar / tambah staf |
| PATCH | `/api/admin/users/:id` | Ubah staf |
| POST | `/api/admin/users/:id/pin` | Reset PIN staf |
| GET | `/api/admin/reports?from=YYYY-MM-DD&to=YYYY-MM-DD` | Laporan rentang tanggal |
| GET | `/api/admin/reports/export.csv?from=&to=` | Unduh CSV pesanan |

## Deploy ke Vercel

- `vercel.json` menetapkan `"framework": "go"`.
- Vercel mendeteksi `go.mod` dan entrypoint `main.go` di root, lalu menjalankan server Go.
- Server membaca `PORT` dari environment (default `8080`).
- Template dan aset `web/` di-embed ke binary sehingga tidak bergantung pada file di server.
- Set `DATABASE_URL` dan `SESSION_SECRET` di Project Settings → Environment Variables.
- `VERCEL` diisi otomatis; aplikasi memaksa Gin mode release saat variabel ini ada.

## Rute

| Metode | Path | Keterangan |
| --- | --- | --- |
| GET | `/` | Halaman utama |
| GET | `/api/status` | Status buka/tutup kedai dalam format JSON |
| GET | `/healthz` | Health check aplikasi dan database |
| GET | `/login` | Layar login PIN staf |
| POST | `/login` | Proses PIN dan pemasangan cookie sesi |
| POST | `/logout` | Hapus cookie sesi dan CSRF |
| GET | `/staff` | Redirect lama ke `/admin` |
| GET | `/kasir` | Layar kasir; wajib login + peran kasir |
| GET | `/kasir/pesanan` | Pesanan aktif (pantau status); kasir/admin |
| GET | `/kasir/riwayat` | Riwayat pesanan per tanggal; kasir/admin |
| GET | `/admin` | Dashboard ringkasan admin; wajib login + peran admin |
| GET | `/admin/menu` | Kelola menu dan kategori; admin |
| GET | `/admin/staf` | Kelola staf dan reset PIN; admin |
| GET | `/admin/laporan` | Laporan penjualan + ekspor CSV; admin |
| GET | `/kds/bar` | Layar barista; wajib login + peran barista/admin |
| GET | `/kds/dapur` | Layar koki; wajib login + peran koki/admin |
| GET | `/api/menu` | Menu + opsi + meja (JSON) |
| POST | `/api/orders` | Buat pesanan + pembayaran + kirim ke KDS |
| GET | `/api/orders` | Pesanan aktif atau riwayat per tanggal (JSON) |
| GET | `/api/kds` | Antrean KDS per stasiun |
| POST | `/api/kds/items/:id/status` | Ubah status item (`diproses`/`siap`) |
| POST | `/api/orders/:id/status` | Tandai pesanan selesai |
| POST | `/api/orders/:id/refund` | Refund penuh pesanan berstatus `dibayar` yang belum diproses KDS (body `alasan` wajib) |
| GET | `/api/admin/summary` | Ringkasan penjualan hari ini (admin) |
| GET | `/static/` | File statis (CSS, JS, gambar) |
| GET | `/media/menu/:id` | Foto menu dari database (publik, cache immutable) |

## Struktur Proyek

```text
.
├── main.go                  # rakit config, database, router, jalankan server
├── main_test.go             # test aset embed/filesystem
├── go.mod, go.sum
├── vercel.json
├── .gitignore
├── .env.example
├── internal
│   ├── config               # pembacaan environment
│   ├── database             # pool pgx + migrations/
│   ├── model                # struct sesuai tabel
│   ├── repository           # query SQL + store in-memory (memory/)
│   ├── service              # aturan bisnis, POS, dan token sesi
│   ├── handler              # handler HTTP
│   ├── middleware           # autentikasi, peran, dan CSRF
│   ├── realtime             # polling/SSE (tahap berikutnya)
│   └── router               # pendaftaran rute
└── web
    ├── templates
    │   ├── layouts/base.html
    │   ├── layouts/auth.html
    │   ├── partials/partials.html
    │   ├── public/index.html
    │   ├── auth/login.html
    │   ├── auth/staff.html
    │   ├── kasir/
    │   ├── kds/
    │   └── admin/
    └── static
        ├── css/style.css
        ├── js/app.js
        └── img/
```

## Verifikasi

```bash
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

Pemeriksaan visual landing dilakukan pada viewport 390px dan 1366px.

## Catatan

- `.gitignore` mengabaikan `*.exe`, `.env`, dan file environment lokal.
- PIN seed adalah nilai demo; ganti sebelum produksi.
- `/staff` kini redirect ke dashboard admin di `/admin`. Layar `/kasir`, `/kasir/pesanan`, `/kasir/riwayat`, `/kds/bar`, dan `/kds/dapur` sudah tersedia.
- Menu dan pesanan memakai PostgreSQL saat `DATABASE_URL` tersedia; mode in-memory hanya dipakai lokal tanpa database.
- Sesi disimpan pada cookie bertanda tangan; logout menghapus cookie, tetapi token yang sudah dicuri tetap berlaku sampai kedaluwarsa.
- `SESSION_SECRET` wajib diganti di produksi; nilainya minimal 32 karakter dan tidak boleh memakai nilai contoh.
- Cache file statis diatur 1 jam melalui middleware `cacheStatic`.
- Gin berjalan di mode `release` secara default; set `GIN_MODE=debug` untuk log rinci saat pengembangan lokal.
- Uang disimpan sebagai integer rupiah pada kolom `BIGINT`.
