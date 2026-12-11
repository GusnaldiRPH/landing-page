# Kedai Rimbun — Landing Page & Sistem Pemesanan

Landing page satu halaman untuk Kedai Rimbun, kedai kopi lokal di Yogyakarta. Halaman menampilkan cerita kedai, menu, ulasan pelanggan, dan informasi kontak lengkap dengan peta lokasi. Repositori ini juga disiapkan untuk sistem pemesanan internal (kasir, bar, dapur, admin) yang akan dibangun bertahap.

## Fitur Landing

- Hero dengan animasi masuk dan navigasi yang berubah saat halaman di-scroll.
- Menu editorial dengan modal detail dan preload gambar.
- Carousel ulasan dengan kontrol jeda dan dukungan `prefers-reduced-motion`.
- Section kontak berisi peta, alamat, jam buka, WhatsApp, email, dan ikon sosial.
- Layout responsif untuk mobile dan desktop.
- Template, CSS, JS, dan aset gambar di-embed ke dalam binary Go.

## Teknologi

- Go + [Gin](https://gin-gonic.com/) + `html/template` + `embed`
- Tailwind CSS v4 melalui CDN browser (tanpa build step npm)
- CSS kustom di `web/static/css/style.css`
- JavaScript vanilla di `web/static/js/app.js`
- Font Newsreader dan DM Sans dari Google Fonts

## Menjalankan

Prasyarat: Go 1.27.4 atau versi kompatibel.

```bash
go run .
```

Buka `http://localhost:8080`.

Port dapat diubah lewat environment variable `PORT`:

```powershell
$env:PORT=8090; go run .
```

Setelah mengubah file di `web/`, restart server karena aset di-embed saat proses build/run.

Konfigurasi lain disiapkan di `.env.example` (salin menjadi `.env` bila perlu). Pada tahap ini halaman publik tetap berjalan tanpa `DATABASE_URL`.

## Deploy ke Vercel

Proyek sudah disiapkan untuk Go Framework Preset di Vercel:

- `vercel.json` menetapkan `"framework": "go"`.
- Vercel mendeteksi `go.mod` dan entrypoint `main.go` di root, lalu menjalankan server Go.
- Server membaca `PORT` dari environment (default `8080`), sesuai kebutuhan Vercel.
- Template dan aset `web/` di-embed ke binary sehingga tidak bergantung pada file di server.
- Commit `go.sum` agar dependensi Gin terpasang saat build.

Setelah push, impor repositori di Vercel dan pastikan Framework Preset bernilai **Go**. Vercel membaca versi Go dari direktif `go` di `go.mod`.

## Rute

| Metode | Path | Keterangan |
| --- | --- | --- |
| GET | `/` | Halaman utama |
| GET | `/api/status` | Status buka/tutup kedai saat ini dalam format JSON |
| GET | `/healthz` | Health check, mengembalikan `ok` |
| GET | `/static/` | File statis (CSS, JS, gambar) |

## Struktur Proyek

```text
.
├── main.go                  # entrypoint: rakit router dan jalankan server
├── main_test.go             # test aset embed/filesystem
├── go.mod, go.sum
├── vercel.json
├── .gitignore
├── .env.example
├── internal
│   ├── config               # konfigurasi environment
│   ├── database             # koneksi PostgreSQL + migrasi
│   ├── model                # struct data
│   ├── repository           # query SQL
│   ├── service              # aturan bisnis
│   ├── handler              # handler HTTP
│   ├── middleware           # autentikasi & peran
│   ├── realtime             # pembaruan layar (polling/SSE)
│   └── router               # pendaftaran rute
└── web
    ├── templates
    │   ├── layouts/base.html
    │   ├── partials/partials.html
    │   ├── public/index.html
    │   ├── kasir/
    │   ├── kds/
    │   └── admin/
    └── static
        ├── css/style.css
        ├── js/app.js
        └── img/
```

Template di-parse dari seluruh `web/templates/*/*.html`. Handler publik merender template `base`, yang memanggil blok `content` dari `public/index.html` dan partial bersama (`header`, `arrow`, `bean`).

## Verifikasi

```bash
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

Pemeriksaan visual dilakukan pada viewport 390px dan 1366px.

## Catatan

- `landing-page-pkl.exe` tidak lagi dilacak Git; `.gitignore` mengabaikan `*.exe` dan `.env`.
- Cache file statis diatur 1 jam melalui middleware `cacheStatic`.
- Gin berjalan di mode `release` secara default agar log debug tidak bocor di produksi; set `GIN_MODE=debug` bila ingin log rinci saat pengembangan.
- `gin.Recovery()` dipakai menggantikan logger bawaan `gin.Default()` karena logging ditangani middleware `logRequests`.
- Pin peta memakai overlay emas di tengah peta karena marker native Google Maps embed tidak selalu muncul untuk query alamat.
