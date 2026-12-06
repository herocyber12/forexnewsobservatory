# Forex News Bot

Ambil kalender berita mingguan ForexFactory, simpan ke SQLite, kirim pengingat ke grup
Telegram **30 dan 5 menit** sebelum berita impact **High/Medium** rilis.
Semua jadwal jalan di dalam Go (tanpa cron Linux).

## Jalankan
```bash
cp .env.example .env        # isi TELEGRAM_BOT_TOKEN
docker compose up -d --build
docker compose run --rm forex-news-bot -test   # kirim pesan tes ke grup
docker compose logs -f
```

Bot harus sudah dimasukkan ke grup `-5377914138`.

## Cara kerja
- Feed diambil saat start lalu tiap `FETCH_INTERVAL` (default 1 jam; feed membatasi request, jangan terlalu sering).
- Tiap 20 detik bot cek event mendatang. Event dengan jam rilis sama digabung jadi satu pesan.
- Riwayat kirim disimpan di tabel `notifications`, jadi restart tidak mengirim ulang.
- Kalau bot baru nyala 10 menit sebelum rilis, hanya pengingat 5 menit yang dikirim.
- Data di `./data/news.db`; event > 30 hari otomatis dihapus.
