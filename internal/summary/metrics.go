package summary

import (
	"example.com/trailsteward/internal/domain"
	"sort"
	"time"
)

func RecentByDate(items []domain.Inspection, limit int) []domain.Inspection {
	copyItems := append([]domain.Inspection(nil), items...)
	sort.Slice(copyItems, func(i, j int) bool { return copyItems[i].VisitDate.After(copyItems[j].VisitDate) })
	if limit > 0 && len(copyItems) > limit {
		copyItems = copyItems[:limit]
	}
	return copyItems
}
func Freshness(now, timeStamp time.Time) string {
	_ = domain.Trail{}
	age := now.Sub(timeStamp)
	if age < time.Hour {
		return "fresh"
	}
	if age < 24*time.Hour {
		return "same-day"
	}
	if age < 7*24*time.Hour {
		return "recent"
	}
	return "stale"
}
