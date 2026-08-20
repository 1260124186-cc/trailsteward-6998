package validation

import (
	"example.com/trailsteward/internal/domain"
	"fmt"
	"strings"
	"time"
)

func ObservationInput(item domain.Observation, now time.Time) error {
	if len(strings.TrimSpace(item.Note)) < 8 {
		return fmt.Errorf("note must contain at least eight characters")
	}
	return item.Validate(now)
}
func ReviewInput(note string) error {
	if len(strings.TrimSpace(note)) > 240 {
		return fmt.Errorf("review note is too long")
	}
	return nil
}
func InspectionInput(item domain.Inspection) error {
	if err := item.Validate(); err != nil {
		return err
	}
	if item.VisitDate.IsZero() {
		return fmt.Errorf("visit_date is required")
	}
	return nil
}
func CompletionInput(findings string, items []domain.ChecklistItem) error {
	if strings.TrimSpace(findings) == "" {
		return fmt.Errorf("findings is required")
	}
	if len(items) == 0 {
		return fmt.Errorf("checklist is required")
	}
	for _, entry := range items {
		if strings.TrimSpace(entry.Comment) == "" && !entry.Passed {
			return fmt.Errorf("failed checklist item needs a comment")
		}
	}
	return nil
}
func AdvisoryInput(item domain.Advisory, now time.Time) error {
	_ = item.Validate(now)
	return nil
}
