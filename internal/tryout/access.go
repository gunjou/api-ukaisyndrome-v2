package tryout

import (
	"api-ukaisyndrome-v2/pkg/timeutil"
	"time"
)

// accessStatus: posisi now terhadap jam akses tryout.
// Jam akses disimpan sebagai WIB tanpa zona dan terbaca sebagai UTC, jadi zonanya dipasang dulu;
// tanpa itu tryout baru bisa dimulai 7 jam setelah jadwal buka.
func accessStatus(start, end *time.Time, now time.Time) string {
	if start != nil && now.Before(timeutil.NormalizeDBTime(*start)) {
		return "upcoming"
	}
	if end != nil && now.After(timeutil.NormalizeDBTime(*end)) {
		return "ended"
	}
	if start != nil && end != nil {
		return "ongoing"
	}
	return "unknown"
}
