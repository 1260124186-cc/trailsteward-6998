package store

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"sync"
	"testing"
	"time"
)

func TestConcurrentObservationCreationKeepsIDsUnique(t *testing.T) {
	ctx := context.Background()
	data := New()
	if err := Seed(ctx, data, time.Now()); err != nil {
		t.Fatal(err)
	}
	const workers = 32
	ids := make(chan string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			item, err := data.SaveObservation(ctx, domain.Observation{TrailID: "trail-pine", Reporter: "ranger", Note: "parallel observation", Severity: domain.SeverityLow, CreatedAt: time.Now()})
			if err != nil {
				t.Error(err)
				return
			}
			ids <- item.ID
		}()
	}
	wg.Wait()
	close(ids)
	seen := map[string]bool{}
	for id := range ids {
		if seen[id] {
			t.Fatalf("duplicate observation id %s", id)
		}
		seen[id] = true
	}
	if len(seen) != workers {
		t.Fatalf("got %d unique IDs", len(seen))
	}
}
