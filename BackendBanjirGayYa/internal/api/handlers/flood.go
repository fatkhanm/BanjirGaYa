package handlers

import (
	"log/slog"
	"net/http"

	"github.com/banjirGaYa/backend/internal/services"
	"github.com/gin-gonic/gin"
)

// FloodHandler holds shared dependencies for flood-related endpoints.
type FloodHandler struct {
	engine   *services.ScoringEngine
	usageSvc *services.UsageService
}

func NewFloodHandler(engine *services.ScoringEngine, usageSvc *services.UsageService) *FloodHandler {
	return &FloodHandler{engine: engine, usageSvc: usageSvc}
}

// ---------------------------------------------------------------------------
// Request / Response types
// ---------------------------------------------------------------------------

type AnalyzeRequest struct {
	Address     string  `json:"address"`
	PropertyURL string  `json:"property_url"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
}

type LocationInfo struct {
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	DisplayName string  `json:"display_name,omitempty"`
	Source      string  `json:"source"` // "coordinates" | "geocoded" | "property_url"
}

type AnalyzeResponse struct {
	Score    float64                 `json:"score"`
	Level    services.RiskLevel      `json:"level"`
	Location LocationInfo            `json:"location"`
	Factors  []services.FactorResult `json:"factors"`
}

// ---------------------------------------------------------------------------
// POST /api/v1/flood/analyze
// ---------------------------------------------------------------------------

func (h *FloodHandler) Analyze(c *gin.Context) {
	var req AnalyzeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Warn("analyze: invalid request body", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Check free usage limit before doing any work.
	ip := c.ClientIP()
	_, err := h.usageSvc.CheckAndIncrement(c.Request.Context(), ip)
	if err != nil {
		slog.Warn("analyze: usage check error", "ip", ip, "error", err)
	}

	loc, ok := h.resolveLocation(c, req)
	if !ok {
		_, err = h.usageSvc.Decrease(c.Request.Context(), ip)
		return // response already written by resolveLocation
	}

	slog.Info("analyze: evaluating flood risk",
		"lat", loc.Lat,
		"lng", loc.Lng,
		"source", loc.Source,
	)

	result := h.engine.Evaluate(loc.Lat, loc.Lng)

	slog.Info("analyze: score computed",
		"score", result.Score,
		"level", result.Level,
		"lat", loc.Lat,
		"lng", loc.Lng,
	)

	c.JSON(http.StatusOK, AnalyzeResponse{
		Score:    result.Score,
		Level:    result.Level,
		Location: loc,
		Factors:  result.Factors,
	})
}

// resolveLocation determines lat/lng from the request, in priority order:
//  1. Explicit lat + lng
//  2. Address → geocode
//  3. Property URL → scraper (not yet implemented)
func (h *FloodHandler) resolveLocation(c *gin.Context, req AnalyzeRequest) (LocationInfo, bool) {
	// 1. Direct coordinates
	if req.Lat != 0 && req.Lng != 0 {
		return LocationInfo{
			Lat:    req.Lat,
			Lng:    req.Lng,
			Source: "coordinates",
		}, true
	}

	// 2. Address → geocode
	if req.Address != "" {
		slog.Info("analyze: geocoding address", "address", req.Address)

		geo, err := services.GeocodeAddress(req.Address)
		if err != nil {
			slog.Warn("analyze: geocoding failed", "address", req.Address, "error", err)
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"error": "could not geocode address: " + err.Error(),
			})
			return LocationInfo{}, false
		}

		return LocationInfo{
			Lat:         geo.Lat,
			Lng:         geo.Lng,
			DisplayName: geo.DisplayName,
			Source:      "geocoded",
		}, true
	}

	// 3. Property URL — scraper not yet implemented
	if req.PropertyURL != "" {
		slog.Info("analyze: property URL received, scraper not yet implemented", "url", req.PropertyURL)
		c.JSON(http.StatusNotImplemented, gin.H{
			"error": "property URL scraping is not yet available; please provide an address or coordinates",
		})
		return LocationInfo{}, false
	}

	// Nothing usable provided
	c.JSON(http.StatusBadRequest, gin.H{
		"error": "provide one of: address, property_url, or lat+lng",
	})
	return LocationInfo{}, false
}
