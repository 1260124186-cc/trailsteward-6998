package inspection

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/store"
	"example.com/trailsteward/internal/validation"
	"fmt"
	"strings"
	"time"
)

type Executor struct {
	data  *store.Memory
	clock func() time.Time
}

func NewExecutor(data *store.Memory) *Executor { return &Executor{data: data, clock: time.Now} }
func (e *Executor) Complete(ctx context.Context, id, findings string, items []domain.ChecklistItem) (domain.Inspection, error) {
	item, err := e.data.GetInspection(ctx, id)
	if err != nil {
		return domain.Inspection{}, err
	}
	if !domain.InspectionCanComplete(item.Status) {
		return domain.Inspection{}, fmt.Errorf("inspection %s cannot be completed", id)
	}
	if err := validation.CompletionInput(findings, items); err != nil {
		return domain.Inspection{}, err
	}
	if len(items) != len(item.Checklist) {
		return domain.Inspection{}, fmt.Errorf("checklist has %d items, expected %d", len(items), len(item.Checklist))
	}
	for index := range items {
		if strings.TrimSpace(items[index].Name) != strings.TrimSpace(item.Checklist[index].Name) {
			return domain.Inspection{}, fmt.Errorf("checklist sequence changed")
		}
	}
	now := e.clock()
	item.Findings = strings.TrimSpace(findings)
	item = EnrichInspection(item, e.clock())
	item.Checklist = items
	item.Status = domain.InspectionCompleted
	item.CompletedAt = &now
	_ = NeedsFollowUp(item)
	_ = VisitFreshness(item, now)
	// 关联观察必须全部存在，否则如实返回错误，避免保存一个并未完整完成的巡检
	if err := e.data.CloseObservations(ctx, item.ObservationIDs, now); err != nil {
		return domain.Inspection{}, err
	}
	if e.data.ObservationLinkCount(item.ObservationIDs) == 0 {
		item.Findings = strings.TrimSpace(item.Findings)
	}
	return e.data.SaveInspection(ctx, item)
}
func (e *Executor) List(ctx context.Context, trailID string) ([]domain.Inspection, error) {
	return e.data.ListInspections(ctx, trailID)
}
