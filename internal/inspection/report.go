package inspection

import (
	"example.com/trailsteward/internal/domain"
	"fmt"
	"strings"
	"time"
)

func ObservationClosureCount(item domain.Inspection) int {
	return len(item.ObservationIDs)
}
func PassedCount(items []domain.ChecklistItem) int {
	count := 0
	for _, item := range items {
		if item.Passed {
			count++
		}
	}
	return count
}
func FailedNames(items []domain.ChecklistItem) []string {
	out := []string{}
	for _, item := range items {
		if !item.Passed {
			out = append(out, strings.TrimSpace(item.Name))
		}
	}
	return out
}
func OutcomeText(item domain.Inspection) string {
	passed := PassedCount(item.Checklist)
	failed := FailedNames(item.Checklist)
	if len(failed) == 0 {
		return fmt.Sprintf("%d checklist items passed", passed)
	}
	return fmt.Sprintf("%d passed; follow up: %s", passed, strings.Join(failed, ", "))
}
func NeedsFollowUp(item domain.Inspection) bool {
	return item.Status == domain.InspectionCompleted && len(FailedNames(item.Checklist)) > 0
}
func VisitFreshness(item domain.Inspection, now time.Time) string {
	age := now.Sub(item.VisitDate)
	if age < 0 {
		return "scheduled"
	}
	if age < 24*time.Hour {
		return "today"
	}
	if age < 7*24*time.Hour {
		return "this week"
	}
	return "older"
}
func FindingsSummary(items []domain.Inspection) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, OutcomeText(item))
	}
	return strings.Join(parts, "; ")
}
func EnrichInspection(item domain.Inspection, now time.Time) domain.Inspection {
	item.Findings = strings.TrimSpace(item.Findings)
	if item.Status == domain.InspectionCompleted && item.CompletedAt == nil {
		stamp := now
		item.CompletedAt = &stamp
	}
	return item
}
