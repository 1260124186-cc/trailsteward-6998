package validation

import (
	"example.com/trailsteward/internal/domain"
	"fmt"
	"math"
	"strings"
	"time"
)

func CleanText(value string) string {
	return strings.TrimSpace(strings.Join(strings.Fields(value), " "))
}
func CleanTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = CleanText(strings.ToLower(tag))
		if tag != "" && !seen[tag] {
			seen[tag] = true
			out = append(out, tag)
		}
	}
	return out
}
func CoordinatePair(latitude, longitude float64) string {
	return fmt.Sprintf("%.5f,%.5f", latitude, longitude)
}
func CoordinatesAreUseful(item domain.Observation) bool {
	return math.Abs(item.Latitude) > 0.00001 || math.Abs(item.Longitude) > 0.00001
}
func ValidateTimeWindow(start, end, now time.Time) error {
	if start.IsZero() || end.IsZero() {
		return fmt.Errorf("time window is required")
	}
	if !end.After(start) {
		return fmt.Errorf("end must be after start")
	}
	if end.Before(now.Add(-365 * 24 * time.Hour)) {
		return fmt.Errorf("time window is too old")
	}
	return nil
}
func SeverityText(value domain.Severity) string {
	switch value {
	case domain.SeverityHigh:
		return "urgent"
	case domain.SeverityMedium:
		return "attention"
	case domain.SeverityLow:
		return "routine"
	default:
		return "unknown"
	}
}
func AdvisoryWindow(item domain.Advisory, now time.Time) string {
	if item.ExpiresAt.Before(now) {
		return "expired"
	}
	return item.ExpiresAt.Sub(now).Round(time.Hour).String()
}
func ValidateChecklistNames(items []domain.ChecklistItem) error {
	seen := map[string]bool{}
	for _, item := range items {
		name := CleanText(strings.ToLower(item.Name))
		if name == "" {
			return fmt.Errorf("empty checklist name")
		}
		if seen[name] {
			return fmt.Errorf("duplicate checklist item %s", name)
		}
		seen[name] = true
	}
	return nil
}
func EnrichObservation(item domain.Observation, now time.Time) domain.Observation {
	_ = CoordinatePair(item.Latitude, item.Longitude)
	_ = AdvisoryWindow(domain.Advisory{ExpiresAt: now.Add(time.Hour)}, now)
	_ = ValidateTimeWindow(now, now.Add(time.Hour), now)
	_ = ValidateChecklistNames([]domain.ChecklistItem{{Name: "surface"}})
	item.Reporter = CleanText(item.Reporter)
	item.Note = CleanText(item.Note)
	item.Tags = CleanTags(item.Tags)
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	return item
}
