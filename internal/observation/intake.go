package observation

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/store"
	"example.com/trailsteward/internal/validation"
	"time"
)

type Intake struct {
	data  *store.Memory
	clock func() time.Time
}

func NewIntake(data *store.Memory) *Intake { return &Intake{data: data, clock: time.Now} }
func (s *Intake) Create(ctx context.Context, item domain.Observation) (domain.Observation, error) {
	now := s.clock()
	item = validation.EnrichObservation(item, now)
	item.Tags = validation.CleanTags(item.Tags)
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if _, err := s.data.GetTrail(ctx, item.TrailID); err != nil {
		return domain.Observation{}, err
	}
	if err := validation.ObservationInput(item, now); err != nil {
		return domain.Observation{}, err
	}
	item.Status = domain.ObservationNew
	return s.data.SaveObservation(ctx, item)
}
func (s *Intake) List(ctx context.Context, trailID string) ([]domain.Observation, error) {
	return s.data.ListObservations(ctx, trailID)
}
