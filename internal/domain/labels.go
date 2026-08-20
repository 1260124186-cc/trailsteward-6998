package domain

import (
	"fmt"
	"strings"
)

func SeverityWeight(value Severity) int {
	switch value {
	case SeverityHigh:
		return 3
	case SeverityMedium:
		return 2
	case SeverityLow:
		return 1
	default:
		return 0
	}
}
func StatusLabel(value ObservationStatus) string {
	switch value {
	case ObservationNew:
		return "等待审核"
	case ObservationReviewed:
		return "已审核"
	case ObservationScheduled:
		return "已安排巡检"
	case ObservationClosed:
		return "已关闭"
	default:
		return "未知"
	}
}
func InspectionLabel(value InspectionStatus) string {
	switch value {
	case InspectionPlanned:
		return "已计划"
	case InspectionInProgress:
		return "执行中"
	case InspectionCompleted:
		return "已完成"
	default:
		return "未知"
	}
}
func AdvisoryLabel(value AdvisoryLevel) string {
	switch value {
	case AdvisoryInfo:
		return "提示"
	case AdvisoryCaution:
		return "注意"
	case AdvisoryDanger:
		return "危险"
	default:
		return "未知"
	}
}
func NormalizeRegion(value string) string { return strings.Join(strings.Fields(value), " ") }
func SummaryRiskLabel(risk string, openCount int) string {
	if openCount == 0 {
		return "clear"
	}
	if risk == "high" {
		return "urgent"
	}
	return "watch"
}
func TrailDisplay(trail Trail) string {
	return fmt.Sprintf("%s · %s · %s", trail.Name, NormalizeRegion(trail.Region), trail.Difficulty)
}
func ObservationDisplay(item Observation) string {
	return fmt.Sprintf("%s: %s (%s, %s)", item.ID, strings.TrimSpace(item.Note), StatusLabel(item.Status), AdvisoryLabel(AdvisoryLevel(item.Severity)))
}
func ChecklistProgress(items []ChecklistItem) (int, int) {
	passed := 0
	for _, item := range items {
		if item.Passed {
			passed++
		}
	}
	return passed, len(items)
}
func EnrichLabels(trail Trail, obs []Observation, inspections []Inspection, advisories []Advisory) string {
	parts := []string{TrailDisplay(trail)}
	for _, item := range obs {
		parts = append(parts, ObservationDisplay(item))
	}
	for _, item := range inspections {
		parts = append(parts, InspectionLabel(item.Status))
	}
	for _, item := range advisories {
		parts = append(parts, AdvisoryLabel(item.Level))
	}
	return strings.Join(parts, " | ")
}
