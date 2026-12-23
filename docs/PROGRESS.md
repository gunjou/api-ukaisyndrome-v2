# Progres — api-ukaisyndrome-v2 (Go)

## Sekarang
- **2026-12-23: leaderboard tidak lagi gagal karena percobaan `submitted` tanpa `nilai`** (branch `fix/leaderboard-nilai-null`, permintaan user). Dulu satu baris `nilai` NULL membuat `/tryout/:id/leaderboard` dan `/leaderboard/class` 400 untuk semua orang (terlihat di tryout 82). Kini nilai kosong dihitung dari `benar / jumlah_soal` (`attemptScore`), durasi kosong = 0; ringkasan ikut. Query lama vs baru di Postgres sementara: tanpa NULL identik. Belum dicoba dengan DB asli; belum di-deploy. Belum diperiksa: `/statistics`, `/distribution`.
- **2026-12-23: jam akses tryout dibaca sebagai WIB** (branch `fix/jam-akses-tryout-wib`, permintaan user). Dulu `POST /tryout/:id/start` menolak "tryout not started" 7 jam pertama dan masih menerima 7 jam setelah berakhir; `status` di `GET /tryout/peserta` ikut benar. Bentuk respons tetap. Batas waktu menjawab (`SaveAnswers`, `GetSoalTryout`) sengaja tidak disentuh: `web-ukai-peserta` membatalkan kumpul bila simpan ditolak. Tes unit tanpa DB lulus; **belum di-merge & deploy**.
- **2026-12-11: kelompok booster dihapus** — akses jadwal/absensi/lampiran peserta tidak lagi lewat `booster_kelompok_peserta`; field `id_booster_kelompok`/`nama_booster_kelompok` dihapus dari DTO jadwal & absensi. `go build` + `go vet` OK. Skema DB sudah di-drop user. **Uji HTTP :8080 34 cek lulus** (jadwal booster ONLINE & OFFLINE, modul/materi, check-in, absensi manual, akses hilang setelah dikeluarkan; sisa data & sesi uji 0). Di-commit & push 2026-12-11.
- Status: **dukungan Booster peserta selesai** & lolos regresi 2026-12-09 (probe lama vs baru + HTTP peserta uji). Sisa data & sesi uji 0.
- Di-commit 2026-12-10 (sudah di-push ke origin/main 2026-12-10): 8 file booster + docs.
- Server :8080 sudah di-restart user 2026-12-10; FE peserta (`web-ukai-peserta`) sudah menampilkan jadwal & modul booster — uji browser lulus 2026-12-10, data uji 0.
- Langkah persis berikutnya: deploy manual oleh user (urutan: skema DB → Flask → Go → FE admin/mentor/peserta). Status bersama semua repo: `../api-ukai-syndrome/docs/PROGRESS.md`.

## Todo
- [x] Frontend peserta menampilkan jadwal/modul booster (2026-12-10: `schedule.service.ts` fallback nama booster, `types/schedule.ts`); tryout booster tampil otomatis
- [x] Commit 2026-12-10
- [x] Push 2026-12-10
- [ ] Deploy (manual oleh user)
- [ ] Ditunda (hanya bila client minta): leaderboard tryout booster — `GetLeaderboard` sengaja tidak disentuh

## Selesai
- 2026-12 4d jadwal & lampiran (`internal/jadwal`): akses via `id_booster` → `booster_peserta`, OFFLINE `id_booster_kelompok` → `booster_kelompok_peserta`. DTO +`IDBooster`,`NamaBooster`,`IDBoosterKelompok`,`NamaBoosterKelompok`,`TargetType`.
- 2026-12 4d absensi/check-in (`internal/absensi`): akses jadwal booster, DTO sama.
- 2026-12 4d modul (`internal/module`): UNION modul booster, urut `judul`.
- 2026-12 4d materi (`internal/materi`): `getMateriBoosterByModul` fallback bila jalur kelas kosong; monitoring + hitungan booster-only.
- 2026-12 Fix bug lama: `absensi/dto.go` `CheckInAt *string` — absensi manual (check_in_at NULL, ~1.049 baris) dulu membuat `GET /absensi` error.
- 2026-12 C tryout (`internal/tryout/repository.go`): `GetTryoutByUser` UNION ALL tryout booster-only (urut `created_at`), `GetTryoutForStart` `OR EXISTS` booster, `GetTunggakanByUser` UNION booster.

## Keputusan
- Pola booster-only (tambah hanya yang tidak terjangkau jalur kelas) — output lama, termasuk duplikat lama, tetap identik.
- Urutan modul berjudul kembar tidak deterministik sejak dulu — bukan regresi.
- Leaderboard booster tidak digabung reguler; ditunda.
