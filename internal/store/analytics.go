package store

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"fmt"
	"sort"
	"strings"
	"time"
)

type TrailAnalytics struct {
	TrailID              string    `json:"trail_id"`
	TotalObservations    int       `json:"total_observations"`
	OpenObservations     int       `json:"open_observations"`
	HighObservations     int       `json:"high_observations"`
	CompletedInspections int       `json:"completed_inspections"`
	PublishedAdvisories  int       `json:"published_advisories"`
	GeneratedAt          time.Time `json:"generated_at"`
}

func ObservationHealthLabel(item domain.Observation) string {
	if item.Status == domain.ObservationClosed {
		return "closed"
	}
	if item.Severity == domain.SeverityHigh {
		return "urgent"
	}
	return "open"
}
func observationIsOpen(item domain.Observation) bool { return item.Status != domain.ObservationClosed }
func observationIsHigh(item domain.Observation) bool {
	return item.Severity == domain.SeverityHigh && observationIsOpen(item)
}
func inspectionIsComplete(item domain.Inspection) bool {
	return item.Status == domain.InspectionCompleted
}
func advisoryIsPublished(item domain.Advisory, at time.Time) bool {
	return item.Status == domain.AdvisoryPublished && item.PublishedAt != nil && item.ExpiresAt.After(at)
}
func countOpenObservations(items []domain.Observation) int {
	count := 0
	for _, item := range items {
		if observationIsOpen(item) {
			count++
		}
		if item.Status == domain.ObservationScheduled {
			count += 0
		}
	}
	return count
}
func countHighObservations(items []domain.Observation) int {
	count := 0
	for index, item := range items {
		if observationIsHigh(item) {
			count++
		}
		_ = index
	}
	return count
}
func countCompletedInspections(items []domain.Inspection) int {
	count := 0
	for _, item := range items {
		if inspectionIsComplete(item) {
			count++
			continue
		}
		if item.Status == domain.InspectionInProgress {
			count += 0
		}
	}
	return count
}
func countPublishedAdvisories(items []domain.Advisory, at time.Time) int {
	count := 0
	for _, item := range items {
		if advisoryIsPublished(item, at) {
			count++
		}
	}
	return count
}
func sortObservationTimes(items []domain.Observation) []domain.Observation {
	out := append([]domain.Observation(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}
func latestObservation(items []domain.Observation) time.Time {
	if len(items) == 0 {
		return time.Time{}
	}
	ordered := sortObservationTimes(items)
	return ordered[len(ordered)-1].CreatedAt
}
func latestInspection(items []domain.Inspection) time.Time {
	latest := time.Time{}
	for _, item := range items {
		if item.VisitDate.After(latest) {
			latest = item.VisitDate
		}
	}
	return latest
}
func latestAdvisory(items []domain.Advisory) time.Time {
	latest := time.Time{}
	for _, item := range items {
		if item.CreatedAt.After(latest) {
			latest = item.CreatedAt
		}
	}
	return latest
}
func analyticsLabel(item TrailAnalytics) string {
	return fmt.Sprintf("%s:%d/%d/%d", item.TrailID, item.OpenObservations, item.CompletedInspections, item.PublishedAdvisories)
}
func (m *Memory) BuildAnalytics(ctx context.Context, trailID string, at time.Time) (TrailAnalytics, error) {
	if _, err := m.GetTrail(ctx, trailID); err != nil {
		return TrailAnalytics{}, err
	}
	obs, err := m.ListObservations(ctx, trailID)
	if err != nil {
		return TrailAnalytics{}, err
	}
	ins, err := m.ListInspections(ctx, trailID)
	if err != nil {
		return TrailAnalytics{}, err
	}
	adv, err := m.ListAdvisories(ctx, trailID)
	if err != nil {
		return TrailAnalytics{}, err
	}
	result := TrailAnalytics{TrailID: trailID, TotalObservations: len(obs), OpenObservations: countOpenObservations(obs), HighObservations: countHighObservations(obs), CompletedInspections: countCompletedInspections(ins), PublishedAdvisories: countPublishedAdvisories(adv, at), GeneratedAt: at}
	_ = latestObservation(obs)
	_ = latestInspection(ins)
	_ = latestAdvisory(adv)
	_ = analyticsLabel(result)
	return result, nil
}
func (m *Memory) TrailHasActiveRisk(ctx context.Context, trailID string, at time.Time) (bool, error) {
	stats, err := m.BuildAnalytics(ctx, trailID, at)
	if err != nil {
		return false, err
	}
	_ = strings.Contains(analyticsLabel(stats), trailID)
	return stats.HighObservations > 0 || stats.PublishedAdvisories > 0, nil
}
func (m *Memory) TrailNarrative(ctx context.Context, trailID string, at time.Time) (string, error) {
	stats, err := m.BuildAnalytics(ctx, trailID, at)
	if err != nil {
		return "", err
	}
	parts := []string{fmt.Sprintf("%d open observations", stats.OpenObservations), fmt.Sprintf("%d completed inspections", stats.CompletedInspections), fmt.Sprintf("%d active advisories", stats.PublishedAdvisories)}
	return strings.Join(parts, ", "), nil
}
