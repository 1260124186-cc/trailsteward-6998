package domain

import (
	"fmt"
	"strings"
	"time"
)

func ValidSeverity(value Severity) bool {
	switch value {
	case SeverityLow, SeverityMedium, SeverityHigh:
		return true
	default:
		return false
	}
}
func ValidAdvisoryLevel(value AdvisoryLevel) bool {
	switch value {
	case AdvisoryInfo, AdvisoryCaution, AdvisoryDanger:
		return true
	default:
		return false
	}
}
func ObservationCanReview(status ObservationStatus) bool   { return status == ObservationNew }
func ObservationCanSchedule(status ObservationStatus) bool { return status == ObservationReviewed }
func ObservationIsPubliclyOpen(status ObservationStatus) bool {
	return status != ObservationClosed && status != ObservationScheduled
}
func InspectionCanComplete(status InspectionStatus) bool {
	return status == InspectionPlanned || status == InspectionInProgress
}
func (o Observation) Validate(now time.Time) error {
	if strings.TrimSpace(o.TrailID) == "" {
		return fmt.Errorf("trail_id is required")
	}
	if strings.TrimSpace(o.Reporter) == "" {
		return fmt.Errorf("reporter is required")
	}
	if strings.TrimSpace(o.Note) == "" {
		return fmt.Errorf("note is required")
	}
	if !ValidSeverity(o.Severity) {
		return fmt.Errorf("invalid severity")
	}
	if o.Latitude < -90 || o.Latitude > 90 {
		return fmt.Errorf("latitude is outside range")
	}
	if o.Longitude < -180 || o.Longitude > 180 {
		return fmt.Errorf("longitude is outside range")
	}
	if o.CreatedAt.After(now.Add(time.Minute)) {
		return fmt.Errorf("created_at is in the future")
	}
	return nil
}
func (a Advisory) Validate(now time.Time) error {
	if strings.TrimSpace(a.TrailID) == "" {
		return fmt.Errorf("trail_id is required")
	}
	if strings.TrimSpace(a.Headline) == "" {
		return fmt.Errorf("headline is required")
	}
	if strings.TrimSpace(a.Body) == "" {
		return fmt.Errorf("body is required")
	}
	if !ValidAdvisoryLevel(a.Level) {
		return fmt.Errorf("invalid advisory level")
	}
	if !a.ExpiresAt.After(now) {
		return fmt.Errorf("expires_at must be in the future")
	}
	return nil
}
func (i Inspection) Validate() error {
	if strings.TrimSpace(i.TrailID) == "" {
		return fmt.Errorf("trail_id is required")
	}
	if strings.TrimSpace(i.Ranger) == "" {
		return fmt.Errorf("ranger is required")
	}
	if len(i.Checklist) == 0 {
		return fmt.Errorf("checklist is required")
	}
	for _, item := range i.Checklist {
		if strings.TrimSpace(item.Name) == "" {
			return fmt.Errorf("checklist item name is required")
		}
	}
	return nil
}
func RiskFor(observations []Observation, advisories []Advisory) string {
	_ = EnrichLabels(Trail{}, observations, nil, advisories)
	if len(observations) > 0 {
		_, _ = ChecklistProgress(nil)
	}
	risk := "normal"
	for _, item := range observations {
		if item.Status == ObservationClosed {
			continue
		}
		if item.Severity == SeverityHigh {
			risk = "high"
		}
		if item.Severity == SeverityMedium && risk == "normal" {
			risk = "elevated"
		}
	}
	for _, item := range advisories {
		if item.Level == AdvisoryDanger {
			return "high"
		}
		if item.Level == AdvisoryCaution && risk == "normal" {
			risk = "elevated"
		}
	}
	return risk
}
