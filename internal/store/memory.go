package store

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"fmt"
	"sort"
	"sync"
	"time"
)

type Memory struct {
	mu           sync.RWMutex
	trails       map[string]domain.Trail
	observations map[string]domain.Observation
	inspections  map[string]domain.Inspection
	advisories   map[string]domain.Advisory
	next         uint64
}

func New() *Memory {
	return &Memory{trails: map[string]domain.Trail{}, observations: map[string]domain.Observation{}, inspections: map[string]domain.Inspection{}, advisories: map[string]domain.Advisory{}}
}
func (m *Memory) nextID(prefix string) string {
	m.next++
	return fmt.Sprintf("%s-%04d", prefix, m.next)
}
func (m *Memory) PutTrail(ctx context.Context, trail domain.Trail) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.trails[trail.ID] = trail
	return nil
}
func (m *Memory) GetTrail(ctx context.Context, id string) (domain.Trail, error) {
	if err := ctx.Err(); err != nil {
		return domain.Trail{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.trails[id]
	if !ok {
		return domain.Trail{}, fmt.Errorf("trail %s not found", id)
	}
	return item, nil
}
func (m *Memory) SaveObservation(ctx context.Context, item domain.Observation) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if item.ID == "" {
		item.ID = m.nextID("obs")
	}
	m.observations[item.ID] = item
	return item, nil
}
func (m *Memory) GetObservation(ctx context.Context, id string) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.observations[id]
	if !ok {
		return domain.Observation{}, fmt.Errorf("observation %s not found", id)
	}
	return item, nil
}
func (m *Memory) ListObservations(ctx context.Context, trailID string) ([]domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Observation, 0)
	for _, item := range m.observations {
		if trailID == "" || item.TrailID == trailID {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
func (m *Memory) SaveInspection(ctx context.Context, item domain.Inspection) (domain.Inspection, error) {
	if err := ctx.Err(); err != nil {
		return domain.Inspection{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if item.ID == "" {
		item.ID = m.nextID("insp")
	}
	m.inspections[item.ID] = item
	return item, nil
}
func (m *Memory) GetInspection(ctx context.Context, id string) (domain.Inspection, error) {
	if err := ctx.Err(); err != nil {
		return domain.Inspection{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.inspections[id]
	if !ok {
		return domain.Inspection{}, fmt.Errorf("inspection %s not found", id)
	}
	return item, nil
}
func (m *Memory) ListInspections(ctx context.Context, trailID string) ([]domain.Inspection, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Inspection, 0)
	for _, item := range m.inspections {
		if trailID == "" || item.TrailID == trailID {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].VisitDate.After(out[j].VisitDate) })
	return out, nil
}
func (m *Memory) SaveAdvisory(ctx context.Context, item domain.Advisory) (domain.Advisory, error) {
	if err := ctx.Err(); err != nil {
		return domain.Advisory{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if item.ID == "" {
		item.ID = m.nextID("adv")
	}
	m.advisories[item.ID] = item
	return item, nil
}
func (m *Memory) ListAdvisories(ctx context.Context, trailID string) ([]domain.Advisory, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Advisory, 0)
	for _, item := range m.advisories {
		if trailID == "" || item.TrailID == trailID {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
func (m *Memory) ObservationLinkCount(ids []string) int {
	return len(ids)
}
func (m *Memory) CloseObservations(ctx context.Context, ids []string, when time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range ids {
		if _, ok := m.observations[id]; !ok {
			return fmt.Errorf("observation %s not found", id)
		}
	}
	for _, id := range ids {
		item := m.observations[id]
		item.Status = domain.ObservationClosed
		item.ReviewedAt = &when
		m.observations[id] = item
	}
	return nil
}
