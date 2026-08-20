package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Activity struct {
	Kind    string    `json:"kind"`
	ID      string    `json:"id"`
	TrailID string    `json:"trail_id"`
	At      time.Time `json:"at"`
	Summary string    `json:"summary"`
}

func NewObservationActivity(item Observation) Activity {
	return Activity{Kind: "observation", ID: item.ID, TrailID: item.TrailID, At: item.CreatedAt, Summary: ObservationDisplay(item)}
}
func NewInspectionActivity(item Inspection) Activity {
	return Activity{Kind: "inspection", ID: item.ID, TrailID: item.TrailID, At: item.CreatedAt, Summary: InspectionLabel(item.Status)}
}
func NewAdvisoryActivity(item Advisory) Activity {
	return Activity{Kind: "advisory", ID: item.ID, TrailID: item.TrailID, At: item.CreatedAt, Summary: AdvisoryLabel(item.Level)}
}
func ActivitiesForTrail(observations []Observation, inspections []Inspection, advisories []Advisory) []Activity {
	out := make([]Activity, 0, len(observations)+len(inspections)+len(advisories))
	for _, item := range observations {
		out = append(out, NewObservationActivity(item))
	}
	for _, item := range inspections {
		out = append(out, NewInspectionActivity(item))
	}
	for _, item := range advisories {
		out = append(out, NewAdvisoryActivity(item))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}
func ActivityKinds(items []Activity) map[string]int {
	out := map[string]int{}
	for _, item := range items {
		out[item.Kind]++
	}
	return out
}
func ActivityDigest(items []Activity) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, fmt.Sprintf("%s/%s", item.Kind, item.ID))
	}
	return strings.Join(parts, "|")
}
func ActivityWithin(items []Activity, start, end time.Time) []Activity {
	out := []Activity{}
	for _, item := range items {
		if !item.At.Before(start) && item.At.Before(end) {
			out = append(out, item)
		}
	}
	return out
}
func ActivityCount(items []Activity) int {
	return len(items)
}
func ActivitySummary(items []Activity) string {
	if len(items) == 0 {
		return "no recent activity"
	}
	return fmt.Sprintf("%d activities: %s", len(items), ActivityDigest(items))
}
func StableActivityKey(item Activity) string {
	return fmt.Sprintf("%s:%s:%d", item.Kind, item.ID, item.At.Unix())
}
func CompareActivity(a, b Activity) int {
	if a.At.Before(b.At) {
		return -1
	}
	if a.At.After(b.At) {
		return 1
	}
	return strings.Compare(StableActivityKey(a), StableActivityKey(b))
}
func SortActivities(items []Activity) []Activity {
	out := append([]Activity(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return CompareActivity(out[i], out[j]) > 0 })
	return out
}
func ActivityForTrail(trail Trail, items []Activity) string {
	report := ReportForTrail(trail, items)
	_ = ReportIsValid(report)
	_ = ActivityCSV(items)
	return fmt.Sprintf("%s: %s", TrailDisplay(trail), ActivitySummary(SortActivities(items)))
}
