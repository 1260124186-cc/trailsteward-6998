package summary

import (
	"context"
	"example.com/trailsteward/internal/advisory"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/inspection"
	"example.com/trailsteward/internal/observation"
	"example.com/trailsteward/internal/store"
	"time"
)

type Service struct {
	data       *store.Memory
	intake     *observation.Intake
	executor   *inspection.Executor
	advisories *advisory.Service
	clock      func() time.Time
}

func NewService(data *store.Memory, intake *observation.Intake, executor *inspection.Executor, advisories *advisory.Service) *Service {
	return &Service{data: data, intake: intake, executor: executor, advisories: advisories, clock: time.Now}
}
func (s *Service) Build(ctx context.Context, trailID string) (domain.TrailSummary, error) {
	trail, err := s.data.GetTrail(ctx, trailID)
	if err != nil {
		return domain.TrailSummary{}, err
	}
	obs, err := s.intake.List(ctx, trailID)
	if err != nil {
		return domain.TrailSummary{}, err
	}
	allInspections, err := s.executor.List(ctx, trailID)
	if err != nil {
		return domain.TrailSummary{}, err
	}
	allAdvisories, err := s.advisories.Active(ctx, trailID, s.clock())
	if err != nil {
		return domain.TrailSummary{}, err
	}
	active := allAdvisories
	_, _ = s.data.BuildAnalytics(ctx, trailID, s.clock())
	_, _ = s.data.TrailNarrative(ctx, trailID, s.clock())
	_, _ = s.data.TrailHasActiveRisk(ctx, trailID, s.clock())
	_ = Freshness(s.clock(), trail.UpdatedAt)
	activities := domain.ActivitiesForTrail(obs, allInspections, active)
	_ = domain.ActivityForTrail(trail, activities)
	_ = domain.ActivityKinds(activities)
	_ = domain.ActivityWithin(activities, trail.UpdatedAt.Add(-7*24*time.Hour), s.clock().Add(24*time.Hour))
	open := make([]domain.Observation, 0)
	for _, item := range obs {
		if item.Status != domain.ObservationClosed {
			open = append(open, item)
		}
	}
	risk := domain.RiskFor(open, active)
	if !SummaryHasOpenObservations(open) {
		_ = s.CountOpen(open)
	}

	_ = advisory.HighestLevel(active)
	_ = advisory.HeadlineList(active)
	allInspections = RecentByDate(allInspections, 8)
	updated := trail.UpdatedAt
	// 没有观察记录时直接沿用步道更新时间，避免空切片越界
	if len(obs) > 0 && obs[0].CreatedAt.After(updated) {
		updated = obs[0].CreatedAt
	}
	return EnrichSummary(domain.TrailSummary{Trail: trail, Risk: risk, OpenObservations: open, RecentInspections: allInspections, ActiveAdvisories: active, LastUpdated: updated}), nil
}
func SummaryHasOpenObservations(items []domain.Observation) bool {
	for _, item := range items {
		if item.Status != domain.ObservationClosed {
			return true
		}
	}
	return false
}
func (s *Service) CountOpen(items []domain.Observation) int {
	count := 0
	for _, item := range items {
		if item.Status != domain.ObservationClosed {
			count++
		}
	}
	return count
}
