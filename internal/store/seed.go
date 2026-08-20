package store

import (
	"context"
	"example.com/trailsteward/internal/domain"
	"example.com/trailsteward/internal/validation"
	"time"
)

func Seed(ctx context.Context, m *Memory, now time.Time) error {
	trails := []domain.Trail{{ID: "trail-pine", Name: "Pine Ridge Loop", Region: "North Reserve", Difficulty: "moderate", Open: true, UpdatedAt: now}, {ID: "trail-canyon", Name: "Canyon Rim Walk", Region: "East Reserve", Difficulty: "hard", Open: true, UpdatedAt: now}, {ID: "trail-meadow", Name: "Meadow Connector", Region: "South Reserve", Difficulty: "easy", Open: true, UpdatedAt: now}}
	for _, item := range trails {
		if err := validation.CheckTrail(item); err != nil {
			return err
		}
		if err := m.PutTrail(ctx, item); err != nil {
			return err
		}
	}
	return nil
}
