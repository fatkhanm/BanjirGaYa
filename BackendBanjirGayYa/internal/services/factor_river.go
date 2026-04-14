package services

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
)

// overpassResponse is the subset of the Overpass API JSON we need.
type overpassResponse struct {
	Elements []overpassElement `json:"elements"`
}

type overpassElement struct {
	Type string  `json:"type"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

// Evaluate finds the nearest OSM river/stream/canal within 3 km using the
// Overpass API, then scores by Haversine distance.
func (f *RiverDistanceFactor) Evaluate(lat, lng float64) (float64, string, error) {
	query := fmt.Sprintf(`[out:json][timeout:10];
(
  way[waterway~"^(river|stream|canal)$"](around:3000,%.6f,%.6f);
  node[waterway~"^(river|stream|canal)$"](around:3000,%.6f,%.6f);
);
out body;
>;
out skel qt;`, lat, lng, lat, lng)

	apiURL := "https://overpass-api.de/api/interpreter?data=" + url.QueryEscape(query)
	resp, err := f.client.Get(apiURL)
	if err != nil {
		return 0, "", fmt.Errorf("overpass API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("overpass API status %d", resp.StatusCode)
	}

	var body overpassResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, "", fmt.Errorf("decode overpass: %w", err)
	}

	minDist := math.MaxFloat64
	for _, el := range body.Elements {
		if el.Type != "node" || el.Lat == 0 {
			continue
		}
		d := haversineM(lat, lng, el.Lat, el.Lon)
		if d < minDist {
			minDist = d
		}
	}

	if minDist == math.MaxFloat64 {
		return 10, "no river or canal found within 3 km", nil
	}

	score := riverDistToScore(minDist)
	return score, riverDistDesc(minDist), nil
}

func haversineM(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6_371_000.0 // Earth radius in metres
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func riverDistToScore(m float64) float64 {
	switch {
	case m <= 100:
		return 95
	case m <= 300:
		return 80
	case m <= 500:
		return 65
	case m <= 1000:
		return 45
	case m <= 2000:
		return 25
	default:
		return 10
	}
}

func riverDistDesc(m float64) string {
	var sb strings.Builder
	if m < 1000 {
		fmt.Fprintf(&sb, "nearest waterway %.0f m away", m)
	} else {
		fmt.Fprintf(&sb, "nearest waterway %.1f km away", m/1000)
	}
	return sb.String()
}
