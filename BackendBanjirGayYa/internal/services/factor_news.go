package services

import (
	"context"
	"fmt"
	"time"
)

// Evaluate counts news-sourced flood_events within 1 km in the last 7 days.
// Recent news reports are a strong real-time signal of active flooding.
func (f *NewsEventsFactor) Evaluate(lat, lng float64) (float64, string, error) {
	if f.db == nil {
		return 0, "", fmt.Errorf("database not connected")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var count int
	err := f.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM flood_events
		WHERE source = 'news'
		  AND ST_DWithin(
			location::geography,
			ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
			1000
		  )
		  AND date >= NOW() - INTERVAL '7 days'
	`, lng, lat).Scan(&count)
	if err != nil {
		return 0, "", fmt.Errorf("query news flood_events: %w", err)
	}

	score := newsToScore(count)
	return score, fmt.Sprintf("%d recent news report(s) of flooding within 1 km (last 7 days)", count), nil
}

func newsToScore(n int) float64 {
	switch {
	case n == 0:
		return 5
	case n == 1:
		return 40
	case n <= 3:
		return 65
	default:
		return 90
	}
}
