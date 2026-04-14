package services

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Evaluate fetches the last 7 days of daily precipitation from Open-Meteo
// (free, no API key) and scores by cumulative rainfall in mm.
func (f *RainfallFactor) Evaluate(lat, lng float64) (float64, string, error) {
	apiURL := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast"+
			"?latitude=%.6f&longitude=%.6f"+
			"&daily=precipitation_sum"+
			"&past_days=7&forecast_days=0"+
			"&timezone=Asia%%2FJakarta",
		lat, lng,
	)

	resp, err := f.client.Get(apiURL)
	if err != nil {
		return 0, "", fmt.Errorf("rainfall API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("rainfall API status %d", resp.StatusCode)
	}

	var body struct {
		Daily struct {
			PrecipitationSum []float64 `json:"precipitation_sum"`
		} `json:"daily"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, "", fmt.Errorf("decode rainfall: %w", err)
	}

	var total float64
	for _, v := range body.Daily.PrecipitationSum {
		total += v
	}

	score := rainfallToScore(total)
	return score, fmt.Sprintf("%.1f mm cumulative rainfall over the past 7 days", total), nil
}

func rainfallToScore(mm float64) float64 {
	switch {
	case mm >= 300:
		return 95
	case mm >= 200:
		return 80
	case mm >= 100:
		return 60
	case mm >= 50:
		return 40
	case mm >= 20:
		return 20
	default:
		return 5
	}
}
