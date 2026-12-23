package tryout

import (
	"testing"
	"time"
)

func TestAccessStatus(t *testing.T) {
	// Seperti dari database: jam WIB terbaca sebagai UTC
	db := func(day, hour, minute int) *time.Time {
		v := time.Date(2026, 12, day, hour, minute, 0, 0, time.UTC)
		return &v
	}
	wib := func(day, hour, minute int) time.Time {
		return time.Date(2026, 12, day, hour, minute, 0, 0, time.FixedZone("WIB", 7*3600))
	}
	start, end := db(23, 13, 0), db(24, 23, 59)

	tests := []struct {
		name       string
		start, end *time.Time
		now        time.Time
		want       string
	}{
		{"sebelum buka", start, end, wib(23, 12, 59), "upcoming"},
		{"tepat jam buka", start, end, wib(23, 13, 0), "ongoing"},
		{"1 jam 17 menit setelah buka", start, end, wib(23, 14, 17), "ongoing"},
		{"now dalam UTC", start, end, wib(23, 14, 17).UTC(), "ongoing"},
		{"menjelang berakhir", start, end, wib(24, 23, 58), "ongoing"},
		{"setelah berakhir", start, end, wib(25, 0, 0), "ended"},
		{"tanpa jam akses", nil, nil, wib(23, 14, 0), "unknown"},
		{"hanya jam buka", start, nil, wib(23, 14, 0), "unknown"},
		{"hanya jam akhir, lewat", nil, end, wib(25, 0, 0), "ended"},
	}
	for _, tt := range tests {
		if got := accessStatus(tt.start, tt.end, tt.now); got != tt.want {
			t.Errorf("%s: dapat %q, seharusnya %q", tt.name, got, tt.want)
		}
	}
}
