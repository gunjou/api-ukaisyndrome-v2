package jadwal

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(r fiber.Router, handler *Handler) {

	jadwal := r.Group("/jadwal")
	jadwal.Get("/", handler.GetJadwalPeserta)
	// lampiran materi: route statis didaftarkan sebelum "/:id"
	jadwal.Get("/materi-summary", handler.GetJumlahLampiranPeserta)
	jadwal.Get("/:id/materi", handler.GetLampiranMateriPeserta)
	jadwal.Get("/:id", handler.GetJadwalPesertaByID)
}