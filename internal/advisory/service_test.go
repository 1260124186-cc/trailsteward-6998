package advisory

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestPublishAndFilterExpiredAdvisory(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	svc := NewService(data)
	future := time.Now().Add(24 * time.Hour)
	item, err := svc.Publish(ctx, domain.Advisory{TrailID: "trail-pine", Headline: "Use caution", Body: "Loose stones near the overlook.", Level: domain.AdvisoryCaution, ExpiresAt: future})
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != domain.AdvisoryPublished {
		t.Fatal(item.Status)
	}
	active, err := svc.Active(ctx, "trail-pine", time.Now())
	if err != nil || len(active) != 1 {
		t.Fatalf("active=%d err=%v", len(active), err)
	}
}
