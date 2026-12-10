package jadwal

import (
	"context"
	"errors"
	"strconv"

	"api-ukaisyndrome-v2/pkg/response"

	"github.com/gofiber/fiber/v2"
)

// ============================================================
// LAMPIRAN MATERI JADWAL (tabel jadwal_materi)
//
// Keamanan disamakan dengan materi umum:
//   - hanya peserta yang punya akses ke jadwal (aturan sama dengan baseJadwalQuery)
//   - hanya materi & lampiran aktif (status = 1)
//   - url r2:// ditukar presigned URL berbatas waktu
//   - is_downloadable dikirim apa adanya, frontend yang menampilkan tombol download
//
// Sengaja TIDAK mencatat materi_progress (lampiran terpisah dari progress modul).
// Visibility materi diabaikan: materi lampiran disimpan "hold" agar tidak tampil di modul.
// ============================================================

// aksesJadwalPeserta: kondisi akses jadwal untuk peserta ($1 = userID), alias tabel jadwal = j.
// Disalin dari aturan baseJadwalQuery (dalam bentuk EXISTS) agar query lama tidak diubah.
const aksesJadwalPeserta = `
	j.status = 1
	AND EXISTS (SELECT 1 FROM users u WHERE u.id_user = j.id_mentor AND u.status = 1)
	AND (
		(
			UPPER(j.type_pertemuan) = 'ONLINE'
			AND EXISTS (
				SELECT 1
				FROM paketkelas pk
				JOIN pesertakelas pks ON pks.id_paketkelas = pk.id_paketkelas
				WHERE pk.id_paketkelas = j.id_paketkelas
				  AND pk.status = 1
				  AND pks.id_user = $1
				  AND pks.status = 1
			)
		)
		OR
		(
			UPPER(j.type_pertemuan) = 'OFFLINE'
			AND EXISTS (
				SELECT 1
				FROM kelompok_belajar kb
				JOIN kelompok_belajar_peserta kbp ON kbp.id_kelompok = kb.id_kelompok
				WHERE kb.id_kelompok = j.id_kelompok
				  AND kb.status = 1
				  AND kbp.id_peserta = $1
				  AND kbp.status = 1
			)
		)
		OR
		(
			j.id_booster IS NOT NULL
			AND EXISTS (
				SELECT 1
				FROM booster_peserta bp_akses
				INNER JOIN booster b_akses
					ON b_akses.id_booster = bp_akses.id_booster
					AND b_akses.status = 1
				WHERE bp_akses.id_booster = j.id_booster
				  AND bp_akses.id_peserta = $1
				  AND bp_akses.status = 1
			)
		)
		OR
		(
			UPPER(j.type_pertemuan) = 'OFFLINE'
			AND j.id_booster_kelompok IS NOT NULL
			AND EXISTS (
				SELECT 1
				FROM booster_kelompok_peserta bkp_akses
				INNER JOIN booster_kelompok bk_akses
					ON bk_akses.id_booster_kelompok = bkp_akses.id_booster_kelompok
					AND bk_akses.status = 1
				WHERE bkp_akses.id_booster_kelompok = j.id_booster_kelompok
				  AND bkp_akses.id_peserta = $1
				  AND bkp_akses.status = 1
			)
		)
	)
`

// LampiranMateriDTO: bentuk sama dengan MateriDTO modul agar frontend bisa memakai komponen yang sama.
type LampiranMateriDTO struct {
	ID             int    `json:"id"`
	Type           string `json:"type"`
	Title          string `json:"title"`
	URL            string `json:"url"`
	IsDownloadable int    `json:"is_downloadable"`
}

// ---------------- repository ----------------

func (r *Repository) GetJumlahLampiranPeserta(ctx context.Context, userID int) (map[string]int, error) {
	query := `
		SELECT jm.id_jadwal, COUNT(DISTINCT jm.id_materi)
		FROM jadwal_materi jm
		JOIN materi m ON m.id_materi = jm.id_materi AND m.status = 1
		JOIN jadwal_kelas j ON j.id_jadwal = jm.id_jadwal
		WHERE jm.status = 1 AND ` + aksesJadwalPeserta + `
		GROUP BY jm.id_jadwal
	`

	rows, err := r.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var idJadwal, jumlah int
		if err := rows.Scan(&idJadwal, &jumlah); err != nil {
			return nil, err
		}
		result[strconv.Itoa(idJadwal)] = jumlah
	}
	return result, rows.Err()
}

func (r *Repository) PesertaPunyaAksesJadwal(ctx context.Context, userID, jadwalID int) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM jadwal_kelas j WHERE j.id_jadwal = $2 AND ` + aksesJadwalPeserta + `)`

	var ok bool
	err := r.DB.QueryRow(ctx, query, userID, jadwalID).Scan(&ok)
	return ok, err
}

func (r *Repository) GetLampiranMateri(ctx context.Context, jadwalID int) ([]LampiranMateriDTO, error) {
	query := `
		SELECT m.id_materi, m.tipe_materi, m.judul, m.url_file, COALESCE(m.is_downloadable, 0)
		FROM jadwal_materi jm
		JOIN materi m ON m.id_materi = jm.id_materi AND m.status = 1
		WHERE jm.id_jadwal = $1 AND jm.status = 1
		ORDER BY jm.created_at ASC, jm.id_jadwal_materi ASC
	`

	rows, err := r.DB.Query(ctx, query, jadwalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]LampiranMateriDTO, 0)
	for rows.Next() {
		var m LampiranMateriDTO
		if err := rows.Scan(&m.ID, &m.Type, &m.Title, &m.URL, &m.IsDownloadable); err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

// ---------------- service ----------------

func (s *Service) GetJumlahLampiranPeserta(ctx context.Context, userID int) (map[string]int, error) {
	return s.Repo.GetJumlahLampiranPeserta(ctx, userID)
}

func (s *Service) GetLampiranMateriPeserta(ctx context.Context, userID, jadwalID int) ([]LampiranMateriDTO, error) {
	ok, err := s.Repo.PesertaPunyaAksesJadwal(ctx, userID, jadwalID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrJadwalNotFound
	}

	items, err := s.Repo.GetLampiranMateri(ctx, jadwalID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].URL, err = s.R2.Sign(ctx, items[i].URL); err != nil {
			return nil, err
		}
	}
	return items, nil
}

// ---------------- handler ----------------

// GetJumlahLampiranPeserta godoc
// @Summary Jumlah lampiran materi per jadwal
// @Description Jumlah materi terlampir per jadwal yang bisa diakses peserta, format {"<id_jadwal>": n}
// @Tags Jadwal
// @Produce json
// @Security BearerAuth
// @Router /jadwal/materi-summary [get]
func (h *Handler) GetJumlahLampiranPeserta(c *fiber.Ctx) error {
	userID, ok := c.Locals("sub").(int)
	if !ok {
		return response.Error(c, 401, "unauthorized", "UNAUTHORIZED", nil)
	}

	data, err := h.Service.GetJumlahLampiranPeserta(c.Context(), userID)
	if err != nil {
		return response.Error(c, 500, err.Error(), "INTERNAL_ERROR", nil)
	}
	return response.Success(c, data)
}

// GetLampiranMateriPeserta godoc
// @Summary Lampiran materi jadwal
// @Description Daftar materi yang dilampirkan pada jadwal (hanya bila peserta punya akses ke jadwal)
// @Tags Jadwal
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID Jadwal"
// @Router /jadwal/{id}/materi [get]
func (h *Handler) GetLampiranMateriPeserta(c *fiber.Ctx) error {
	userID, ok := c.Locals("sub").(int)
	if !ok {
		return response.Error(c, 401, "unauthorized", "UNAUTHORIZED", nil)
	}

	jadwalID, err := c.ParamsInt("id")
	if err != nil || jadwalID <= 0 {
		return response.Error(c, 400, "invalid jadwal id", "BAD_REQUEST", nil)
	}

	data, err := h.Service.GetLampiranMateriPeserta(c.Context(), userID, jadwalID)
	if err != nil {
		if errors.Is(err, ErrJadwalNotFound) {
			return response.Error(c, 404, "jadwal tidak ditemukan", "NOT_FOUND", nil)
		}
		return response.Error(c, 500, err.Error(), "INTERNAL_ERROR", nil)
	}
	return response.Success(c, data)
}
