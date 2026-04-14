package services

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---------------------------------------------------------------------------
// Output types
// ---------------------------------------------------------------------------

// RiskLevel classifies a numeric score into a human-readable tier.
type RiskLevel string

const (
	RiskLow    RiskLevel = "LOW"
	RiskMedium RiskLevel = "MEDIUM"
	RiskHigh   RiskLevel = "HIGH"
)

// FactorResult holds a single factor's contribution to the final score.
type FactorResult struct {
	Name         string  `json:"name"`
	Score        float64 `json:"score"`        // raw score for this factor (0–100)
	Weight       float64 `json:"weight"`       // e.g. 0.25
	Contribution float64 `json:"contribution"` // Score × Weight
	Description  string  `json:"description"`
	Available    bool    `json:"available"` // false when real data is not yet wired
}

// ScoreResult is the final output of the scoring engine.
type ScoreResult struct {
	Score   float64        `json:"score"` // composite 0–100
	Level   RiskLevel      `json:"level"`
	Factors []FactorResult `json:"factors"`
}

// ---------------------------------------------------------------------------
// Factor interface
// ---------------------------------------------------------------------------

// Factor is implemented by each data-source module.
// Plug real implementations in by satisfying this interface.
type Factor interface {
	// Name is a stable identifier used in FactorResult.
	Name() string
	// Weight is the factor's share of the final score (all weights must sum to 1.0).
	Weight() float64
	// Evaluate returns a raw score 0–100 and a human description for lat/lng.
	Evaluate(lat, lng float64) (score float64, description string, err error)
}

// ---------------------------------------------------------------------------
// ScoringEngine
// ---------------------------------------------------------------------------

// ScoringEngine holds all registered factors and computes the composite score.
type ScoringEngine struct {
	factors []Factor
}

// NewDefaultEngine returns an engine pre-loaded with all six scoring factors.
// Pass a nil db to start without a database; DB-backed factors will return
// a graceful "unavailable" result until a connection is provided.
func NewDefaultEngine(db *pgxpool.Pool) *ScoringEngine {
	hc := &http.Client{Timeout: 10 * time.Second}
	e := &ScoringEngine{}
	e.factors = []Factor{
		&ElevationFactor{client: hc},
		// &HistoricalFloodFactor{db: db},
		&RiverDistanceFactor{client: hc},
		&InaRiskFactor{db: db},
		&RainfallFactor{client: hc},
		&NewsEventsFactor{db: db},
	}
	return e
}

// RegisterFactor replaces an existing factor (matched by name) or appends it.
func (e *ScoringEngine) RegisterFactor(f Factor) {
	for i, existing := range e.factors {
		if existing.Name() == f.Name() {
			e.factors[i] = f
			return
		}
	}
	e.factors = append(e.factors, f)
}

// Evaluate computes the composite flood risk score for a coordinate.
// Errors from individual factors are captured in the description — a single
// unavailable source does not fail the whole request.
func (e *ScoringEngine) Evaluate(lat, lng float64) ScoreResult {
	var total float64
	results := make([]FactorResult, 0, len(e.factors))

	for _, f := range e.factors {
		raw, desc, err := f.Evaluate(lat, lng)
		available := err == nil

		if err != nil {
			desc = fmt.Sprintf("unavailable: %v", err)
			raw = 0
		}

		raw = clamp(raw, 0, 100)
		contribution := raw * f.Weight()

		results = append(results, FactorResult{
			Name:         f.Name(),
			Score:        math.Round(raw*100) / 100,
			Weight:       f.Weight(),
			Contribution: math.Round(contribution*100) / 100,
			Description:  desc,
			Available:    available,
		})

		total += contribution
	}

	total = clamp(total, 0, 100)

	return ScoreResult{
		Score:   math.Round(total*100) / 100,
		Level:   scoreToLevel(total),
		Factors: results,
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func scoreToLevel(score float64) RiskLevel {
	switch {
	case score >= 70:
		return RiskHigh
	case score >= 40:
		return RiskMedium
	default:
		return RiskLow
	}
}

// ---------------------------------------------------------------------------
// Factor struct declarations
// Methods are implemented in factor_*.go files in this package.
// ---------------------------------------------------------------------------

// ElevationFactor scores risk based on elevation via Open-Meteo API.
// Low elevation = higher flood risk (Jabodetabek avg ~8 m).
type ElevationFactor struct{ client *http.Client }

func (f *ElevationFactor) Name() string    { return "elevation" }
func (f *ElevationFactor) Weight() float64 { return 0.25 }

// HistoricalFloodFactor scores risk from past flood_events records near the point.
// PostGIS: ST_DWithin(location, point, 500m) over last 5 years.
type HistoricalFloodFactor struct{ db *pgxpool.Pool }

func (f *HistoricalFloodFactor) Name() string    { return "historical_flood" }
func (f *HistoricalFloodFactor) Weight() float64 { return 0.25 }

// RiverDistanceFactor scores risk based on distance to nearest OSM waterway.
// Uses Overpass API — closer river = higher risk.
type RiverDistanceFactor struct{ client *http.Client }

func (f *RiverDistanceFactor) Name() string    { return "river_distance" }
func (f *RiverDistanceFactor) Weight() float64 { return 0.15 }

// InaRiskFactor scores risk from BNPB InaRISK zone classification.
// PostGIS: ST_Within(point, polygon) on inarisk_zones.
type InaRiskFactor struct{ db *pgxpool.Pool }

func (f *InaRiskFactor) Name() string    { return "inarisk" }
func (f *InaRiskFactor) Weight() float64 { return 0.15 }

// RainfallFactor scores risk based on 7-day cumulative precipitation via Open-Meteo.
type RainfallFactor struct{ client *http.Client }

func (f *RainfallFactor) Name() string    { return "rainfall" }
func (f *RainfallFactor) Weight() float64 { return 0.15 }

// NewsEventsFactor scores risk from recent news-sourced flood_events near the point.
// PostGIS: source='news', ST_DWithin 1 km, last 7 days.
type NewsEventsFactor struct{ db *pgxpool.Pool }

func (f *NewsEventsFactor) Name() string    { return "news_events" }
func (f *NewsEventsFactor) Weight() float64 { return 0.25 }
