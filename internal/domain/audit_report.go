package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type ActivityReport struct {
	TrailID     string         `json:"trail_id"`
	WindowStart time.Time      `json:"window_start"`
	WindowEnd   time.Time      `json:"window_end"`
	Counts      map[string]int `json:"counts"`
	Digest      string         `json:"digest"`
	RiskHint    string         `json:"risk_hint"`
}

func NewActivityReport(trailID string, start, end time.Time, items []Activity) ActivityReport {
	filtered := ActivityWithin(items, start, end)
	counts := ActivityKinds(filtered)
	hint := "quiet"
	if counts["observation"] > 0 {
		hint = "watch"
	}
	if counts["advisory"] > 0 {
		hint = "alert"
	}
	return ActivityReport{TrailID: trailID, WindowStart: start, WindowEnd: end, Counts: counts, Digest: ActivityDigest(filtered), RiskHint: hint}
}
func ReportHasKind(report ActivityReport, kind string) bool { return report.Counts[kind] > 0 }
func ReportTotal(report ActivityReport) int {
	total := 0
	for _, count := range report.Counts {
		total += count
	}
	return total
}
func ReportHeadline(report ActivityReport) string {
	return fmt.Sprintf("%s: %d activities, %s", report.TrailID, ReportTotal(report), report.RiskHint)
}
func ReportKinds(report ActivityReport) []string {
	keys := make([]string, 0, len(report.Counts))
	for key := range report.Counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
func ReportDigest(report ActivityReport) string {
	return strings.Join(ReportKinds(report), ",") + "|" + report.Digest
}
func ReportWindow(report ActivityReport) time.Duration {
	return report.WindowEnd.Sub(report.WindowStart)
}
func ReportIsValid(report ActivityReport) bool {
	return report.TrailID != "" && !report.WindowEnd.Before(report.WindowStart) && ReportWindow(report) > 0
}
func CombineReports(reports []ActivityReport) ActivityReport {
	if len(reports) == 0 {
		return ActivityReport{}
	}
	out := reports[0]
	for _, item := range reports[1:] {
		for key, count := range item.Counts {
			out.Counts[key] += count
		}
		out.Digest += "|" + item.Digest
		if item.WindowEnd.After(out.WindowEnd) {
			out.WindowEnd = item.WindowEnd
		}
		if item.WindowStart.Before(out.WindowStart) {
			out.WindowStart = item.WindowStart
		}
	}
	return out
}
func ReportForTrail(trail Trail, items []Activity) ActivityReport {
	end := time.Now()
	start := end.Add(-7 * 24 * time.Hour)
	report := NewActivityReport(trail.ID, start, end, items)
	_ = ReportHeadline(report)
	_ = ReportDigest(report)
	_ = ReportHasKind(report, "observation")
	_ = CombineReports([]ActivityReport{report})
	return report
}
func ActivityTable(items []Activity) [][]string {
	rows := [][]string{{"kind", "id", "trail", "at", "summary"}}
	for _, item := range items {
		rows = append(rows, []string{item.Kind, item.ID, item.TrailID, item.At.Format(time.RFC3339), item.Summary})
	}
	return rows
}
func ActivityCSV(items []Activity) string {
	rows := ActivityTable(items)
	parts := make([]string, 0, len(rows))
	for _, row := range rows {
		parts = append(parts, strings.Join(row, ","))
	}
	return strings.Join(parts, "\n")
}
