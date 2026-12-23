# Catatan historis integrasi MinIO

Catatan lama merujuk instance eksternal dan contoh kredensial yang sudah tidak boleh digunakan. Tidak ada klaim status layanan saat ini. [README](README.md) dan [contoh environment](.env.example) menjelaskan kontrak yang didukung.

- Sediakan bucket privat sendiri. Gunakan kredensial khusus aplikasi dan akses seminimal mungkin. Jangan membuat bucket ebook publik.
- `cmd/test-minio` hanya menguji izin HEAD. Untuk uji baca/tulis lokal, gunakan `go test -v ./internal/handlers -run TestEBookRoundTrip`. Tes tidak menggunakan konfigurasi cloud.
- Migrasi metadata URL lama menjadi key `ebooks/…` memerlukan pemetaan dan backup terverifikasi. Tidak dijalankan otomatis. Rotasi material historis di luar Git.

Sebelum cutover, cocokkan ukuran dan checksum objek pada sumber dan tujuan, uji izin baca di lingkungan terpisah, lalu pertahankan salinan asal sampai rollback tidak diperlukan.
