package services

import (
	"context"
	"fmt"
	"time"
)

// Evaluate counts flood_events within 500 m of the point over the last 5 years.
// Uses the generated `location` GEOMETRY column and PostGIS ST_DWithin.
func (f *HistoricalFloodFactor) Evaluate(lat, lng float64) (float64, string, error) {
	if f.db == nil {
		return 0, "", fmt.Errorf("database not connected")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var count int
	err := f.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM flood_events
		WHERE ST_DWithin(
			location::geography,
			ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
			500
		)
		AND date >= NOW() - INTERVAL '5 years'
	`, lng, lat).Scan(&count)
	if err != nil {
		return 0, "", fmt.Errorf("query flood_events: %w", err)
	}

	score := historicalToScore(count)
	return score, fmt.Sprintf("%d recorded flood(s) within 500 m in the past 5 years", count), nil
}

func historicalToScore(n int) float64 {
	switch {
	case n == 0:
		return 5
	case n <= 2:
		return 30
	case n <= 5:
		return 55
	case n <= 10:
		return 75
	default:
		return 95
	}
}
