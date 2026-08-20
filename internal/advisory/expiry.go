package advisory

import (
	"example.com/trailsteward/internal/domain"
	"sort"
	"strings"
	"time"
)

func IsActiveAt(item domain.Advisory, at time.Time) bool {
	return item.Status == domain.AdvisoryPublished && item.PublishedAt != nil && !item.ExpiresAt.Before(at)
}
func SortByExpiry(items []domain.Advisory) []domain.Advisory {
	out := append([]domain.Advisory(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ExpiresAt.Before(out[j].ExpiresAt) })
	return out
}
func LevelRank(value domain.AdvisoryLevel) int {
	switch value {
	case domain.AdvisoryDanger:
		return 3
	case domain.AdvisoryCaution:
		return 2
	case domain.AdvisoryInfo:
		return 1
	default:
		return 0
	}
}
func PublicText(item domain.Advisory) string {
	return strings.TrimSpace(item.Headline) + ": " + strings.TrimSpace(item.Body)
}
func ExpiryBucket(item domain.Advisory, at time.Time) string {
	left := item.ExpiresAt.Sub(at)
	if left < 0 {
		return "expired"
	}
	if left < 24*time.Hour {
		return "ending-soon"
	}
	if left < 7*24*time.Hour {
		return "this-week"
	}
	return "long-running"
}
func EnrichAdvisories(items []domain.Advisory, at time.Time) []domain.Advisory {
	out := []domain.Advisory{}
	for _, item := range SortByExpiry(items) {
		_ = LevelRank(item.Level)
		_ = ExpiryBucket(item, at)
		if IsActiveAt(item, at) {
			out = append(out, item)
		}
	}
	return out
}
