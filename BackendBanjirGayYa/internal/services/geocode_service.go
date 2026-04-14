package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const (
	nominatimBaseURL = "https://nominatim.openstreetmap.org/search"
	geocodeTimeout   = 10 * time.Second
)

type GeocodeResult struct {
	Lat         float64
	Lng         float64
	DisplayName string
}

type geocodeCache struct {
	mu    sync.RWMutex
	store map[string]GeocodeResult
}

var cache = &geocodeCache{
	store: make(map[string]GeocodeResult),
}

func (c *geocodeCache) get(key string) (GeocodeResult, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.store[key]
	return v, ok
}

func (c *geocodeCache) set(key string, v GeocodeResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = v
}

type nominatimResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
}

// GeocodeAddress converts a free-text address to lat/lng using Nominatim.
// Results are cached in memory for the process lifetime.
func GeocodeAddress(address string) (GeocodeResult, error) {
	if address == "" {
		return GeocodeResult{}, fmt.Errorf("address is empty")
	}

	if cached, ok := cache.get(address); ok {
		return cached, nil
	}

	params := url.Values{}
	params.Set("q", address)
	params.Set("format", "json")
	params.Set("limit", "1")
	params.Set("countrycodes", "id") // limit to Indonesia

	reqURL := nominatimBaseURL + "?" + params.Encode()

	client := &http.Client{Timeout: geocodeTimeout}
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return GeocodeResult{}, fmt.Errorf("building request: %w", err)
	}
	// Nominatim requires a User-Agent identifying the application
	req.Header.Set("User-Agent", "BanjirGaYa/1.0 (banjirGaYa.id)")

	resp, err := client.Do(req)
	if err != nil {
		return GeocodeResult{}, fmt.Errorf("geocoding request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GeocodeResult{}, fmt.Errorf("nominatim returned status %d", resp.StatusCode)
	}

	var results []nominatimResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return GeocodeResult{}, fmt.Errorf("decoding response: %w", err)
	}

	if len(results) == 0 {
		return GeocodeResult{}, fmt.Errorf("no results found for address: %q", address)
	}

	lat, err := strconv.ParseFloat(results[0].Lat, 64)
	if err != nil {
		return GeocodeResult{}, fmt.Errorf("parsing lat: %w", err)
	}
	lng, err := strconv.ParseFloat(results[0].Lon, 64)
	if err != nil {
		return GeocodeResult{}, fmt.Errorf("parsing lng: %w", err)
	}

	result := GeocodeResult{
		Lat:         lat,
		Lng:         lng,
		DisplayName: results[0].DisplayName,
	}

	cache.set(address, result)

	return result, nil
}
