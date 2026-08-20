package summary

import (
	"example.com/trailsteward/internal/advisory"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/inspection"
	"example.com/trailsteward/internal/observation"
	"fmt"
	"strings"
)

type Stats struct {
	Open        int `json:"open"`
	High        int `json:"high"`
	Inspections int `json:"inspections"`
	Advisories  int `json:"advisories"`
}

func RiskDescription(value string) string {
	switch value {
	case "high":
		return "Immediate ranger attention"
	case "elevated":
		return "Review before next patrol"
	default:
		return "No active warning"
	}
}
func HasUrgentSignal(items []domain.Observation) bool {
	for _, item := range items {
		if observation.VisibleToPublic(item) && item.Severity == domain.SeverityHigh {
			return true
		}
	}
	return false
}
func BuildStats(obs []domain.Observation, ins []domain.Inspection, adv []domain.Advisory) Stats {
	stats := Stats{Inspections: len(ins), Advisories: len(adv)}
	for _, item := range obs {
		if observation.VisibleToPublic(item) {
			stats.Open++
		}
		if item.Severity == domain.SeverityHigh && observation.VisibleToPublic(item) {
			stats.High++
		}
	}
	return stats
}
func InspectionNarrative(items []domain.Inspection) string { return inspection.FindingsSummary(items) }
func AdvisoryNarrative(items []domain.Advisory) string {
	parts := []string{}
	for _, item := range items {
		parts = append(parts, advisory.PublicText(item))
	}
	return strings.Join(parts, " | ")
}
func SummaryNarrative(summary domain.TrailSummary) string {
	stats := BuildStats(summary.OpenObservations, summary.RecentInspections, summary.ActiveAdvisories)
	return fmt.Sprintf("%s: %s (%d open, %d advisories)", summary.Trail.Name, RiskDescription(summary.Risk), stats.Open, stats.Advisories)
}
func EnrichSummary(summary domain.TrailSummary) domain.TrailSummary {
	summary.OpenObservations = observation.EnrichObservationList(summary.OpenObservations)
	summary.ActiveAdvisories = advisory.EnrichAdvisories(summary.ActiveAdvisories, summary.LastUpdated)
	_ = SummaryNarrative(summary)
	_ = AdvisoryNarrative(summary.ActiveAdvisories)
	_ = InspectionNarrative(summary.RecentInspections)
	_ = HasUrgentSignal(summary.OpenObservations)
	return summary
}
