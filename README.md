# Smartlet / Swiflet backend (legacy)

API Go/Gin untuk konten, ebook, dan IoT. PostgreSQL menyimpan metadata, TimescaleDB menyimpan pembacaan, dan MQTT memakai kontrak lama `sensors/+/data`, bukan protokol gateway SwiftLead. S3-compatible storage opsional untuk berkas. Tidak ada target deployment otomatis.

## Alur data

```mermaid
flowchart LR
  C[Client] -->|Bearer JWT| G[Gin API]
  G --> P[(PostgreSQL)]
  G -->|Optional| O[Private S3 bucket]
  M[MQTT] --> I[Ingestion]
  I --> T[(TimescaleDB)]
```

[Referensi API](docs/API_Spec.yaml) · [Konfigurasi contoh](.env.example) · [Batas deployment](DEPLOYMENT.md)

## Build dan tes

Gunakan Go 1.24+ (CI Go 1.27) dan Docker Compose v2 untuk stack lokal. Tidak perlu database atau kredensial untuk build dan unit test.

```sh
go mod download
go test -race ./...
go vet ./...
go build -o ./bin/ ./cmd/...
```

`cmd/server` adalah API. `cmd/debug-server` khusus loopback, `cmd/test-minio` memeriksa bucket dengan HEAD. `cmd/test-traefik-upload` menulis dan menghapus objek uji; `cmd/set-bucket-policy` dapat mempublikasikan isi bucket. Kedua alat mutasi memerlukan opt-in eksplisit. Jangan jalankan pada storage nyata untuk tes. Tidak ada target Makefile.

## Konfigurasi lokal

Salin `.env.example` menjadi `.env` privat. Isi `DB_PASSWORD`, `TIMESCALE_PASSWORD` dan `JWT_SECRET` unik (minimal 32 karakter untuk JWT). File `.env.deploy` lama tidak dimuat oleh Go dan bukan template. Compose memetakan host database dan broker ke nama service internal. File SQL di `migrations/` dijalankan pada volume baru. Jangan daur ulang volume produksi.

```sh
docker compose config -q
docker compose up -d --build
curl -fsS http://127.0.0.1:8080/health
```

`GET /health` adalah liveness (`status: healthy`), bukan verifikasi dependensi. Untuk menjalankan `go run ./cmd/server` tanpa Compose, sediakan sendiri kedua database dan broker lokal yang dapat dijangkau. Lihat [catatan overlay](DEPLOYMENT.md).

## Akses dan pemecahan masalah

- `POST /v1/auth/register` tidak menerima `role` atau `status`. `GET /v1/users` hanya menampilkan profil sendiri; GET/PATCH/DELETE `/v1/users/:id` menolak identitas lain. Tidak ada peran admin tepercaya pada token lama. Login akun berstatus 2 ditolak.
- `401`: gunakan Bearer dari login, bukan query string. `403`: cocokkan ID profil dengan subjek login. `501`: operasi masih berupa rancangan.
- `503` pada ebook: periksa ketiga variabel koneksi dan bucket. `404`: simpan key, bukan URL. Tes CI memakai S3Mock sekali pakai; bukan bukti koneksi ke cloud.
- Jika inisialisasi DB gagal, periksa nama database, healthcheck, dan volume yang sudah berisi data. Jangan menghapus volume sebagai langkah perbaikan.

## Ebook dan batas fitur

Gunakan JWT dari `POST /v1/auth/login` sebagai Bearer. Isi `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_REGION` hanya untuk bucket privat terpisah yang sudah dibuat. Kosongkan kedua key bila storage tidak digunakan (upload/unduh 503). Tidak ada pembuatan bucket atau perubahan policy saat startup.

1. `POST /v1/upload/ebook` multipart `ebook`, dokumen nonkosong maksimal 50 MiB (`pdf`, `epub`, `mobi`, `doc`, `docx`). Simpan `key` dari hasil 200, bukan URL.
2. `POST /v1/ebooks` dengan `title` dan `file_path` berisi key `ebooks/…` tersebut. Metadata lama berisi URL memerlukan migrasi eksplisit.
3. `GET /v1/ebooks/:id/download` mengalirkan byte attachment, bukan URL publik. Objek hilang/key tidak valid 404, kegagalan storage 502. Hapus metadata tidak menghapus objek otomatis.

Tes memakai bucket sementara lokal, tanpa storage cloud. Konten ebook dapat diakses pengguna terautentikasi; belum ada model lisensi per pengguna. Validasi ekstensi bukan pemindaian isi. Video, pasar/panen, request layanan, transaksi, membership dan pembuatan user melalui `/v1/users` belum diimplementasikan (501). Bukti panen belum memiliki route. [Spesifikasi lama](docs/API_Spec.yaml) juga mencakup rancangan, bukan bukti semua fitur sudah aktif.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run `go fmt ./...` and `go vet ./...`
6. Submit a pull request

## 📝 License

Tidak ada lisensi eksplisit dalam sumber. Ketersediaan publik bukan izin redistribusi.

## 📞 Support

For support and questions, please contact the development team.
