# Kedai Rimbun — Landing Page

Landing page satu halaman untuk Kedai Rimbun, kedai kopi lokal di Yogyakarta. Halaman menampilkan cerita kedai, menu, ulasan pelanggan, dan informasi kontak lengkap dengan peta lokasi.

## Fitur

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
├── main.go
├── main_test.go
├── go.mod
├── go.sum
├── vercel.json
├── README.md
└── web
    ├── templates
    │   ├── index.html
    │   └── partials.html
    └── static
        ├── css/style.css
        ├── js/app.js
        └── img/
```

## Data Halaman

Data utama berada di struct `Page` pada `main.go` dan dirender oleh template:

- `Address` — alamat kedai.
- `Hours` — daftar jam buka 7 hari (`[]OpeningHour`) beserta penanda `IsToday`.
- `Status` — status buka/tutup saat ini (`OpenStatus`) untuk badge dan `/api/status`.
- `Contacts` — nomor telepon dan email dalam bentuk link `tel:`/`mailto:`.
- `WhatsApp` — tautan WhatsApp.
- `MapsURL` — tautan rute Google Maps.
- `MapsEmbed` — URL embed peta.
- `Email` — tautan `mailto:` untuk footer dan ikon email.
- `Instagram`, `TikTok`, `Facebook` — tautan media sosial di section kontak (placeholder hingga URL resmi diisi).
- `Patokan`, `Parkir` — informasi patokan lokasi dan ketersediaan parkir di section kontak.

`MapsEmbed` dan `MapsURL` dibangun dari `Address` agar tidak ada alamat yang di-hardcode di template.

## Status Pengerjaan Section Kontak

- [x] Tahap 1 — peta fokus ke alamat, pin, filter, hover, dan tinggi responsif.
- [x] Tahap 2 — CTA WhatsApp di atas, ikon WhatsApp dihapus dari baris sosial, telepon/email clickable.
- [x] Tahap 3 — status buka/tutup dinamis, data jam 7 hari, endpoint `/api/status`, polling.
- [x] Tahap 4 — perbaikan kontras, aksesibilitas, dan tooltip ikon sosial.
- [x] Tahap 5 — ukuran label, tracking, dan kontras WCAG AA.
- [x] Tahap 6 — header scrolled, radius 16px, serta baris Patokan dan Parkir.

## Verifikasi

```bash
gofmt -l main.go
go vet ./...
go test ./...
```

Unit test berada di `main_test.go`. Pemeriksaan visual dilakukan pada viewport 390px dan 1366px.

## Catatan

- `landing-page-pkl.exe` ikut ter-track di repository; hati-hati saat menjalankan `go build` karena binary tersebut dapat tertimpa.
- Cache file statis diatur 1 jam melalui middleware `cacheStatic`.
- Gin berjalan di mode `release` secara default agar log debug tidak bocor di produksi; set `GIN_MODE=debug` bila ingin log rinci saat pengembangan.
- `gin.Recovery()` dipakai menggantikan logger bawaan `gin.Default()` karena logging ditangani middleware `logRequests`.
- Pin peta memakai overlay emas di tengah peta karena marker native Google Maps embed tidak selalu muncul untuk query alamat.
