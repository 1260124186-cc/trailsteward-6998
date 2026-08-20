package advisory

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestAdvisoryAtExactExpiryIsNoLongerActive(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC)
	data := store.New()
	if err := store.Seed(ctx, data, now); err != nil {
		t.Fatal(err)
	}
	svc := NewService(data)
	svc.clock = func() time.Time { return now }
	if _, err := svc.Publish(ctx, domain.Advisory{TrailID: "trail-pine", Headline: "Caution", Body: "Water crossing", Level: domain.AdvisoryCaution, ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	active, err := svc.Active(ctx, "trail-pine", now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("expired advisories=%d", len(active))
	}
}
func TestFutureAdvisoryRemainsVisible(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	data := store.New()
	if err := store.Seed(ctx, data, now); err != nil {
		t.Fatal(err)
	}
	svc := NewService(data)
	if _, err := svc.Publish(ctx, domain.Advisory{TrailID: "trail-pine", Headline: "Heads up", Body: "Loose stones", Level: domain.AdvisoryInfo, ExpiresAt: now.Add(2 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	active, err := svc.Active(ctx, "trail-pine", now)
	if err != nil || len(active) != 1 {
		t.Fatalf("active=%d err=%v", len(active), err)
	}
}
