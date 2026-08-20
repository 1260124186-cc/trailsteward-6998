package advisory

import (
	"example.com/trailsteward/internal/domain"
	"sort"
	"strings"
)

func HighestLevel(items []domain.Advisory) domain.AdvisoryLevel {
	best := domain.AdvisoryInfo
	rank := map[domain.AdvisoryLevel]int{domain.AdvisoryInfo: 1, domain.AdvisoryCaution: 2, domain.AdvisoryDanger: 3}
	for _, item := range items {
		if rank[item.Level] > rank[best] {
			best = item.Level
		}
	}
	return best
}
func HeadlineList(items []domain.Advisory) string {
	copyItems := append([]domain.Advisory(nil), items...)
	sort.Slice(copyItems, func(i, j int) bool { return copyItems[i].ExpiresAt.Before(copyItems[j].ExpiresAt) })
	parts := make([]string, 0, len(copyItems))
	for _, item := range copyItems {
		parts = append(parts, strings.TrimSpace(item.Headline))
	}
	return strings.Join(parts, "; ")
}
