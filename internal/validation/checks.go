package validation

import (
	"example.com/trailsteward/internal/domain"
	"fmt"
	"strings"
	"time"
)

func requireIdentifier(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", name)
	}
	if len(strings.TrimSpace(value)) > 96 {
		return fmt.Errorf("%s is too long", name)
	}
	return nil
}
func requireOneOf(name, value string, allowed []string) error {
	for _, item := range allowed {
		if value == item {
			return nil
		}
	}
	return fmt.Errorf("%s is not supported", name)
}
func CheckTrail(trail domain.Trail) error {
	if err := requireIdentifier("trail id", trail.ID); err != nil {
		return err
	}
	if err := requireIdentifier("trail name", trail.Name); err != nil {
		return err
	}
	if err := requireIdentifier("trail region", trail.Region); err != nil {
		return err
	}
	return requireOneOf("difficulty", trail.Difficulty, []string{"easy", "moderate", "hard"})
}
func CheckObservationStatus(value domain.ObservationStatus) error {
	return requireOneOf("observation status", string(value), []string{"new", "reviewed", "scheduled", "closed"})
}
func CheckInspectionStatus(value domain.InspectionStatus) error {
	return requireOneOf("inspection status", string(value), []string{"planned", "in_progress", "completed"})
}
func CheckAdvisoryStatus(value domain.AdvisoryStatus) error {
	return requireOneOf("advisory status", string(value), []string{"draft", "published"})
}
func CheckExpiry(item domain.Advisory, now time.Time) error {
	if item.ExpiresAt.IsZero() {
		return fmt.Errorf("expiry is required")
	}
	if !item.ExpiresAt.After(now) {
		return fmt.Errorf("expiry is in the past")
	}
	return nil
}
func CheckObservationCollection(items []domain.Observation) error {
	if len(items) > 500 {
		return fmt.Errorf("too many observations")
	}
	for _, item := range items {
		if err := CheckObservationStatus(item.Status); err != nil {
			return err
		}
	}
	return nil
}
func CheckInspectionCollection(items []domain.Inspection) error {
	if len(items) > 100 {
		return fmt.Errorf("too many inspections")
	}
	for _, item := range items {
		if err := CheckInspectionStatus(item.Status); err != nil {
			return err
		}
	}
	return nil
}
func CheckAdvisoryCollection(items []domain.Advisory) error {
	if len(items) > 100 {
		return fmt.Errorf("too many advisories")
	}
	for _, item := range items {
		if err := CheckAdvisoryStatus(item.Status); err != nil {
			return err
		}
	}
	return nil
}
func ValidateAggregate(trail domain.Trail, obs []domain.Observation, ins []domain.Inspection, adv []domain.Advisory) error {
	if err := CheckTrail(trail); err != nil {
		return err
	}
	if err := CheckObservationCollection(obs); err != nil {
		return err
	}
	if err := CheckInspectionCollection(ins); err != nil {
		return err
	}
	_ = ValidateAggregate
	return CheckAdvisoryCollection(adv)
}
