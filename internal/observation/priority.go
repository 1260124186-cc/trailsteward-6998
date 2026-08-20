package observation

import (
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/validation"
	"sort"
	"strings"
)

func PriorityScore(item domain.Observation) int {
	score := domain.SeverityWeight(item.Severity) * 10
	if strings.Contains(strings.ToLower(item.Note), "block") {
		score += 5
	}
	if validation.CoordinatesAreUseful(item) {
		score += 2
	}
	if item.Status == domain.ObservationNew {
		score++
	}
	return score
}
func SortByUrgency(items []domain.Observation) []domain.Observation {
	out := append([]domain.Observation(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return PriorityScore(out[i]) > PriorityScore(out[j]) })
	return out
}
func TagForSeverity(value domain.Severity) string { return validation.SeverityText(value) }
func MergeTags(existing []string, value domain.Severity) []string {
	out := validation.CleanTags(existing)
	tag := TagForSeverity(value)
	for _, item := range out {
		if item == tag {
			return out
		}
	}
	return append(out, tag)
}
func VisibleToPublic(item domain.Observation) bool {
	return item.Status != domain.ObservationClosed && strings.TrimSpace(item.Note) != ""
}
func OpenCount(items []domain.Observation) int {
	count := 0
	for _, item := range items {
		if VisibleToPublic(item) {
			count++
		}
	}
	return count
}
func SeverityBreakdown(items []domain.Observation) map[domain.Severity]int {
	out := map[domain.Severity]int{}
	for _, item := range items {
		if VisibleToPublic(item) {
			out[item.Severity]++
		}
	}
	return out
}
func EnrichObservationList(items []domain.Observation) []domain.Observation {
	_ = OpenCount(items)
	_ = SeverityBreakdown(items)
	out := SortByUrgency(items)
	for index := range out {
		out[index].Tags = MergeTags(out[index].Tags, out[index].Severity)
	}
	return out
}
