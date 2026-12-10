# Development — api-ukaisyndrome-v2

## Menjalankan
- `go build -o ./tmp/main ./cmd` (atau `air`, lihat `.air.toml`). Server user: :8080 (jangan dimatikan).
- Server sementara untuk uji: build ke scratchpad lalu `APP_PORT=8090 <binary>`; matikan setelah selesai.
- Siap jika `GET /api/v2/tryout/peserta` tanpa token → 401.

## Cara uji aman
1. **Probe lama vs baru**: salin kode lama (backup) & baru, buat `cmd/zz_probe*/main.go` sementara yang memanggil fungsi repository dengan user nyata, build ke binary, **hapus folder `cmd/zz_probe*` segera setelah build**, bandingkan output JSON.
2. **HTTP peserta uji**: buat user peserta uji (DB), token JWT ditandatangani `JWT_SECRET` (PyJWT) dengan platform `test4d` + `jti`, set sesi `redis-cli SET session:peserta:test4d:<id>:<jti> ...`, panggil :8090.
3. Cleanup di `finally`: hapus user/booster/jadwal/absensi/hasil uji + `DEL` sesi Redis; cek sisa 0.

Catatan kode status yang sudah ada: check-in sukses 200, sudah check-in 400 `ALREADY_CHECKED_IN`.
Skrip uji (sementara, di scratchpad sesi): `test_booster_tahap4d*.py`, `test_booster_tahapC.py`.
