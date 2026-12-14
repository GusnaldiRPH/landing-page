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
- bcrypt untuk hash password staf
- Tailwind CSS v4 melalui CDN browser (tanpa build step npm)
- CSS kustom di `web/static/css/style.css`
- JavaScript vanilla di `web/static/js/app.js`

## Konfigurasi Environment

Salin `.env.example` menjadi `.env` bila ingin menyimpan nilai lokal, lalu set variabel berikut di shell/IDE. Aplikasi membaca langsung dari environment (tidak memuat `.env` otomatis).

| Variabel | Bawaan | Keterangan |
| --- | --- | --- |
| `PORT` | `8080` | Port server lokal; Vercel mengisi otomatis. |
| `DATABASE_URL` | kosong | Koneksi PostgreSQL. Bila kosong, halaman publik tetap jalan tanpa database. |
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

Buka `http://localhost:8080`. Tanpa `DATABASE_URL`, landing page tetap tampil dan `/healthz` mengembalikan `ok`.

Setelah mengubah file di `web/`, restart server karena aset di-embed saat proses build/run.

## Autentikasi Staf

Halaman internal memakai akun staf di tabel `users` dan cookie sesi bertanda tangan.

- Buka `http://localhost:8080/login` untuk masuk.
- Setelah login, staf diarahkan ke `/staff`. Halaman ini sementara sampai layar peran dibangun.
- Peran yang tersedia: `admin`, `kasir`, `barista`, dan `koki`.
- Cookie sesi `kedai_session` berlaku 8 jam, `HttpOnly`, `SameSite=Lax`, dan `Secure` di produksi.
- Form login/logout memakai token CSRF double-submit melalui cookie `kedai_csrf`.

Di produksi (`VERCEL` terisi), aplikasi berhenti saat start bila `SESSION_SECRET` masih default/placeholder atau kurang dari 32 karakter. Isi nilai acak panjang melalui Environment Variables Vercel.

Seed admin masih memakai hash placeholder. Ganti hash sebelum mencoba login (lihat bagian Akun Admin Awal).

## Database dan Migrasi

Siapkan database PostgreSQL kosong (Supabase, Neon, atau lokal). Jalankan migrasi berurutan:

```powershell
psql $env:DATABASE_URL -f internal/database/migrations/001_init.sql
psql $env:DATABASE_URL -f internal/database/migrations/002_seed.sql
```

Di Supabase/Neon, buka SQL Editor lalu tempel isi `001_init.sql` terlebih dahulu, kemudian `002_seed.sql`.

Migrasi membuat:

- Tabel `users`, `categories`, `menu_items`, `option_groups`, `options`, `menu_item_option_groups`, `dining_tables`, `orders`, `order_items`, `order_item_options`, `payments`, `order_status_logs`, dan `daily_counters`.
- Indeks dan CHECK constraint untuk peran, stasiun, tipe pesanan, status, serta nilai uang.
- Fungsi `next_daily_number(p_tanggal DATE)` yang memakai `INSERT ... ON CONFLICT DO UPDATE ... RETURNING` agar nomor urut harian tetap unik meskipun beberapa kasir menyimpan bersamaan.

Setelah database terhubung, `/healthz` mengembalikan `ok db=up`. Bila database dikonfigurasi tetapi tidak dapat dihubungi, endpoint mengembalikan HTTP 503 dengan pesan error.

## Akun Admin Awal

Seed membuat user `admin` dengan hash bcrypt placeholder dari string acak yang tidak disimpan di repo. Akun ini belum bisa dipakai login sampai Anda mengganti hash-nya.

Buat hash password baru (jalankan dari root proyek):

```powershell
$tmp = ".\hashpw_tmp\main.go"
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
        fmt.Fprintln(os.Stderr, "pemakaian: go run .\\hashpw_tmp\\main.go <password>")
        os.Exit(1)
    }
    hash, err := service.HashPassword(os.Args[1])
    if err != nil {
        panic(err)
    }
    fmt.Println(hash)
}
'@ | Set-Content -Encoding ASCII $tmp
go run $tmp "password-baru-anda"
Remove-Item -Recurse -Force (Split-Path $tmp)
```

Salin hash yang tercetak, lalu jalankan di SQL Editor/psql:

```sql
UPDATE users
SET password_hash = '<hash-baru>'
WHERE username = 'admin';
```

Jangan pernah menyimpan password asli atau hash produksi di repo.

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
| GET | `/login` | Form login staf |
| POST | `/login` | Proses login dan pemasangan cookie sesi |
| POST | `/logout` | Hapus cookie sesi dan CSRF |
| GET | `/staff` | Dashboard staf sementara; wajib login |
| GET | `/static/` | File statis (CSS, JS, gambar) |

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
│   ├── repository           # query SQL
│   ├── service              # aturan bisnis dan token sesi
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
- Hash bcrypt seed adalah placeholder; ganti sebelum login.
- `/staff` adalah halaman sementara. Layar kasir, KDS, dan admin akan menggantikannya pada tahap berikutnya.
- Sesi disimpan pada cookie bertanda tangan; logout menghapus cookie, tetapi token yang sudah dicuri tetap berlaku sampai kedaluwarsa.
- `SESSION_SECRET` wajib diganti di produksi; nilainya minimal 32 karakter dan tidak boleh memakai nilai contoh.
- Cache file statis diatur 1 jam melalui middleware `cacheStatic`.
- Gin berjalan di mode `release` secara default; set `GIN_MODE=debug` untuk log rinci saat pengembangan lokal.
- Uang disimpan sebagai integer rupiah pada kolom `BIGINT`.
