# api-ukaisyndrome-v2 — backend API peserta (Go Fiber)

Backend v2 untuk aplikasi peserta UKAI Syndrome: jadwal, lampiran, absensi/check-in, modul, materi, tryout. Admin & mentor dilayani Flask `../api-ukai-syndrome` (lihat CLAUDE.md di sana). DB PostgreSQL yang sama.

## Arsitektur
- Go 1.25, Fiber, pgx. Entry `cmd/main.go`, wiring `internal/app`, config `pkg/config` (`.env`, godotenv tidak menimpa env var → `APP_PORT=8090` bisa dipakai).
- Modul `internal/<domain>/`: `handler` → `service` → `repository.go` (raw SQL) + `dto.go`.
- Auth peserta: JWT + **sesi Redis wajib** `session:<role>:<platform>:<id>` (web/mobile) atau `...:<id>:<jti>` (platform lain) — `internal/auth/middleware.go`.
- Swagger hasil generate di `docs/` (`docs.go`, `swagger.*`) — jangan diedit manual.
- Fitur berjalan: **Booster** — referensi tabel & aturan di `../api-ukai-syndrome/docs/BOOSTER.md`.

## Batasan (jangan melebar)
- Kerjakan hanya yang ada di `docs/PROGRESS.md`. Ide baru → tawarkan sebagai opsi.
- **Endpoint & data yang sudah jalan tidak boleh berubah perilaku.** Akses booster ditambah sebagai cabang (`OR EXISTS` / `UNION`) untuk item yang tidak terjangkau jalur kelas; output lama dibuktikan identik (probe lama vs baru).
- Skema DB dikelola lewat Flask/user (SQL dijalankan manual oleh user).
- Tidak menambah dependency tanpa persetujuan. **Di luar cakupan**: leaderboard booster, forum booster.

## Aturan kerja (wajib)
- **Konfirmasi dulu** sebelum apa pun yang mengubah kode/alur/data (edit, build yang menimpa, commit, uji yang menulis DB/Redis). Membaca & SELECT boleh.
- Jangan pakai/ganggu sesi akun peserta asli; uji pakai user uji + sesi Redis uji, lalu hapus (sisa 0).
- Server :8080 milik user — jangan dimatikan; uji pakai server sementara :8090. User restart :8080 manual.
- Jangan tampilkan `.env`. Respons singkat, Bahasa Indonesia, **selalu akhiri dengan opsi langkah berikutnya**.

## Urutan baca
1. File ini. 2. `docs/PROGRESS.md`. 3. Bila perlu: `docs/DEVELOPMENT.md`, `../api-ukai-syndrome/docs/BOOSTER.md`.

## Wajib setelah tiap tugas
- Perbarui `docs/PROGRESS.md` (Todo + **Sekarang**); bila fitur lintas service, perbarui juga PROGRESS Flask.
