package r2

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestSign(t *testing.T) {
	ctx := context.Background()
	var nilP *Presigner
	if u, _ := nilP.Sign(ctx, "r2://a.mp4"); u != "r2://a.mp4" {
		t.Fatalf("nil presigner harus membiarkan url, dapat %s", u)
	}
	p := New("https://acc.r2.cloudflarestorage.com", "bkt", "AK", "SK", time.Hour)
	drive := "https://drive.google.com/file/d/x/view"
	if u, _ := p.Sign(ctx, drive); u != drive {
		t.Fatalf("url drive berubah: %s", u)
	}
	u, err := p.Sign(ctx, "r2://library/ab-x.mp4")
	if err != nil || !strings.Contains(u, "library/ab-x.mp4") || !strings.Contains(u, "X-Amz-Signature=") || !strings.Contains(u, "X-Amz-Expires=3600") {
		t.Fatalf("presign salah: %s %v", u, err)
	}
}
