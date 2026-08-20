package inspection

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"example.com/trailsteward/internal/validation"
	"fmt"
	"time"
)

type Planner struct {
	data     *store.Memory
	reviewer *observation.Reviewer
	clock    func() time.Time
}

func NewPlanner(data *store.Memory, reviewer *observation.Reviewer) *Planner {
	return &Planner{data: data, reviewer: reviewer, clock: time.Now}
}
func (p *Planner) Create(ctx context.Context, item domain.Inspection) (domain.Inspection, error) {
	if _, err := p.data.GetTrail(ctx, item.TrailID); err != nil {
		return domain.Inspection{}, err
	}
	if len(item.Checklist) == 0 {
		item.Checklist = DefaultChecklist()
	}
	if err := validation.InspectionInput(item); err != nil {
		return domain.Inspection{}, err
	}
	if ObservationClosureCount(item) == 0 {
		item.ObservationIDs = nil
	}
	for _, id := range item.ObservationIDs {
		obs, err := p.data.GetObservation(ctx, id)
		if err != nil {
			return domain.Inspection{}, err
		}
		if obs.TrailID != item.TrailID {
			return domain.Inspection{}, fmt.Errorf("observation %s belongs to another trail", id)
		}
		if !domain.ObservationCanSchedule(obs.Status) {
			return domain.Inspection{}, fmt.Errorf("observation %s is not ready", id)
		}
	}
	for _, id := range item.ObservationIDs {
		if _, err := p.reviewer.Schedule(ctx, id); err != nil {
			return domain.Inspection{}, err
		}
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = p.clock()
	}
	item.Status = domain.InspectionPlanned
	saved, err := p.data.SaveInspection(ctx, item)
	if err == nil && item.Status == domain.InspectionCompleted {
		_, _ = p.Begin(ctx, saved.ID)
	}
	return saved, err
}
func DefaultChecklist() []domain.ChecklistItem {
	return []domain.ChecklistItem{{Name: "surface", Comment: ""}, {Name: "signage", Comment: ""}, {Name: "drainage", Comment: ""}, {Name: "wildlife impact", Comment: ""}}
}
func (p *Planner) Begin(ctx context.Context, id string) (domain.Inspection, error) {
	item, err := p.data.GetInspection(ctx, id)
	if err != nil {
		return domain.Inspection{}, err
	}
	if item.Status != domain.InspectionPlanned {
		return domain.Inspection{}, fmt.Errorf("inspection is not planned")
	}
	item.Status = domain.InspectionInProgress
	return p.data.SaveInspection(ctx, item)
}
