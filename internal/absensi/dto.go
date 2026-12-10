package absensi

import "time"

type AbsensiPesertaDTO struct {
	IDAbsensiPeserta int    `json:"id_absensi_peserta"`
	IDJadwal         int    `json:"id_jadwal"`
	TypePertemuan    string `json:"type_pertemuan"`

	// ONLINE  -> terisi id_paketkelas / nama_kelas
	// OFFLINE -> terisi id_kelompok / nama_kelompok
	IDPaketKelas *int    `json:"id_paketkelas"`
	NamaKelas    *string `json:"nama_kelas"`
	IDKelompok   *int    `json:"id_kelompok"`
	NamaKelompok *string `json:"nama_kelompok"`

	IDBooster           *int    `json:"id_booster"`
	NamaBooster         *string `json:"nama_booster"`
	IDBoosterKelompok   *int    `json:"id_booster_kelompok"`
	NamaBoosterKelompok *string `json:"nama_booster_kelompok"`
	// KELAS | KELOMPOK | BOOSTER | BOOSTER_KELOMPOK
	TargetType string `json:"target_type"`

	IDPeserta       int     `json:"id_peserta"`
	NamaPeserta     string  `json:"nama_peserta"`
	NicknamePeserta *string `json:"nickname_peserta"`
	Topik           *string `json:"topik"`
	Catatan         *string `json:"catatan"`

	StatusKehadiran  string   `json:"status_kehadiran"`
	CheckInAt        *string  `json:"check_in_at"` // NULL untuk absensi manual oleh mentor
	Latitude         *float64 `json:"latitude"`
	Longitude        *float64 `json:"longitude"`
	LocationAccuracy *float64 `json:"location_accuracy"`

	JenisAbsensi         string  `json:"jenis_absensi"`
	BuktiKehadiranURL    *string `json:"bukti_kehadiran_url"`
	StatusVerifikasi     string  `json:"status_verifikasi"`
	AlasanAbsensiSusulan *string `json:"alasan_absensi_susulan"`
}

type AbsensiPesertaStatusDTO struct {
	IDAbsensiPeserta     *int    `json:"id_absensi_peserta"`
	IDJadwal             int     `json:"id_jadwal"`
	StatusKehadiran      *string `json:"status_kehadiran"`
	CheckInAt            *string `json:"check_in_at"`
	SudahAbsen           bool    `json:"sudah_absen"`
	JenisAbsensi         *string `json:"jenis_absensi"`
	BuktiKehadiranURL    *string `json:"bukti_kehadiran_url"`
	StatusVerifikasi     *string `json:"status_verifikasi"`
	AlasanAbsensiSusulan *string `json:"alasan_absensi_susulan"`
	KehadiranDisahkan    bool    `json:"kehadiran_disahkan"`
	// BELUM_MULAI, BERLANGSUNG, atau SELESAI
	StatusMentor string `json:"status_mentor"`
}

type CheckInPesertaRequest struct {
	IDJadwal         int      `json:"id_jadwal"`
	Latitude         *float64 `json:"latitude"`
	Longitude        *float64 `json:"longitude"`
	LocationAccuracy *float64 `json:"location_accuracy"`
}

type CekLokasiCheckInDTO struct {
	Siap bool `json:"siap"`
	// SIAP, OUTSIDE_RADIUS, atau GPS_ACCURACY_LOW
	Kode  string `json:"kode"`
	Pesan string `json:"pesan"`
}

type MentorCheckInDTO struct {
	IDAbsensiMentor int
	IDJadwal        int
	TypePertemuan   string
	CheckInAt       time.Time
	CheckOutAt      *time.Time
	Latitude        *float64
	Longitude       *float64
	Accuracy        *float64
}

type AbsensiSusulanRequest struct {
	IDJadwal             int    `json:"id_jadwal"`
	AlasanAbsensiSusulan string `json:"alasan_absensi_susulan"`
}

type AbsensiSusulanDTO struct {
	IDAbsensiPeserta     int       `json:"id_absensi_peserta"`
	IDJadwal             int       `json:"id_jadwal"`
	IDPeserta            int       `json:"id_peserta"`
	StatusKehadiran      string    `json:"status_kehadiran"`
	CheckInAt            time.Time `json:"check_in_at"`
	JenisAbsensi         string    `json:"jenis_absensi"`
	BuktiKehadiranURL    string    `json:"bukti_kehadiran_url"`
	StatusVerifikasi     string    `json:"status_verifikasi"`
	AlasanAbsensiSusulan *string   `json:"alasan_absensi_susulan"`
}