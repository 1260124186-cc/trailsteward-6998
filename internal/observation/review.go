package observation

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/store"
	"example.com/trailsteward/internal/validation"
	"fmt"
	"strings"
	"time"
)

type Reviewer struct {
	data  *store.Memory
	clock func() time.Time
}

func NewReviewer(data *store.Memory) *Reviewer { return &Reviewer{data: data, clock: time.Now} }
func (s *Reviewer) Review(ctx context.Context, id, note string) (domain.Observation, error) {
	if err := validation.ReviewInput(note); err != nil {
		return domain.Observation{}, err
	}
	item, err := s.data.GetObservation(ctx, id)
	if err != nil {
		return domain.Observation{}, err
	}
	if !domain.ObservationCanReview(item.Status) {
		return domain.Observation{}, fmt.Errorf("observation %s cannot be reviewed from %s", id, item.Status)
	}
	now := s.clock()
	// 审核完成仅改变状态到 reviewed，保持可安排巡检；实际巡检创建时再迁移到 scheduled
	item.Status = domain.ObservationReviewed
	if item.Severity == domain.SeverityHigh {
		item.Tags = append(item.Tags, "priority")
	}
	item.ReviewNote = strings.TrimSpace(note)
	item.Tags = MergeTags(item.Tags, item.Severity)
	item.ReviewedAt = &now
	return s.data.SaveObservation(ctx, item)
}
func (s *Reviewer) Schedule(ctx context.Context, id string) (domain.Observation, error) {
	item, err := s.data.GetObservation(ctx, id)
	if err != nil {
		return domain.Observation{}, err
	}
	if !domain.ObservationCanSchedule(item.Status) {
		return domain.Observation{}, fmt.Errorf("observation %s cannot be scheduled", id)
	}
	item.Status = domain.ObservationScheduled
	return s.data.SaveObservation(ctx, item)
}
