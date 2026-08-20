package advisory

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/store"
	"testing"
	"time"
)

func TestExpiredAdvisoryIsRejected(t *testing.T) {
	ctx := context.Background()
	data := store.New()
	if err := store.Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	_, err := NewService(data).Publish(ctx, domain.Advisory{TrailID: "trail-pine", Headline: "Closed", Body: "The route is not safe.", Level: domain.AdvisoryDanger, ExpiresAt: time.Now().Add(-time.Hour)})
	if err == nil {
		t.Fatal("expired advisory was accepted")
	}
}
