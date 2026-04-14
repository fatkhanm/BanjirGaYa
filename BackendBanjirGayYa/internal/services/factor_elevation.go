package services

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Evaluate fetches elevation from the Open-Meteo free API (no key required).
// Endpoint: GET https://api.open-meteo.com/v1/elevation?latitude=X&longitude=Y
func (f *ElevationFactor) Evaluate(lat, lng float64) (float64, string, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/elevation?latitude=%.6f&longitude=%.6f",
		lat, lng,
	)
	resp, err := f.client.Get(url)
	if err != nil {
		return 0, "", fmt.Errorf("elevation API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("elevation API status %d", resp.StatusCode)
	}

	var body struct {
		Elevation []float64 `json:"elevation"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, "", fmt.Errorf("decode elevation: %w", err)
	}
	if len(body.Elevation) == 0 {
		return 0, "", fmt.Errorf("empty elevation response")
	}

	elev := body.Elevation[0]
	score := elevationToScore(elev)
	return score, fmt.Sprintf("%.1f m above sea level", elev), nil
}

// elevationToScore maps meters above sea level to a risk score.
// Jabodetabek average is ~8 m; below 10 m is considered high-risk.
func elevationToScore(m float64) float64 {
	switch {
	case m <= 0:
		return 100
	case m <= 5:
		return 85
	case m <= 10:
		return 70
	case m <= 20:
		return 50
	case m <= 50:
		return 25
	default:
		return 10
	}
}
