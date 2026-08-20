package advisory

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/store"
	"example.com/trailsteward/internal/validation"
	"strings"
	"time"
)

type Service struct {
	data  *store.Memory
	clock func() time.Time
}

func NewService(data *store.Memory) *Service { return &Service{data: data, clock: time.Now} }
func (s *Service) Publish(ctx context.Context, item domain.Advisory) (domain.Advisory, error) {
	now := s.clock()
	if _, err := s.data.GetTrail(ctx, item.TrailID); err != nil {
		return domain.Advisory{}, err
	}
	item.Headline = strings.TrimSpace(item.Headline)
	item.Body = strings.TrimSpace(item.Body)
	item.ExpiresAt = item.ExpiresAt.UTC()
	if err := validation.CheckExpiry(item, now); err != nil {
		return domain.Advisory{}, err
	}
	if err := validation.AdvisoryInput(item, now); err != nil {
		return domain.Advisory{}, err
	}
	item.Status = domain.AdvisoryPublished
	item.CreatedAt = now
	item.PublishedAt = &now
	return s.data.SaveAdvisory(ctx, item)
}
func (s *Service) Active(ctx context.Context, trailID string, at time.Time) ([]domain.Advisory, error) {
	items, err := s.data.ListAdvisories(ctx, trailID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Advisory, 0, len(items))
	for _, item := range EnrichAdvisories(items, at) {
		out = append(out, item)
	}
	return out, nil
}
