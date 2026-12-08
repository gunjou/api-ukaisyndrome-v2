package jadwal

import (
	"context"

	"api-ukaisyndrome-v2/pkg/r2"
)

type Service struct {
	Repo *Repository
	R2   *r2.Presigner // untuk url video lampiran materi (r2://)
}

func (s *Service) GetJadwalPeserta(ctx context.Context, userID int) ([]JadwalDTO, error) {

	return s.Repo.GetJadwalPeserta(
		ctx,
		userID,
	)
}

func (s *Service) GetJadwalPesertaByID(ctx context.Context, userID int, jadwalID int) (*JadwalDTO, error) {

	return s.Repo.GetJadwalPesertaByID(
		ctx,
		userID,
		jadwalID,
	)
}