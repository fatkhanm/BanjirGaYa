package models

import "time"

// FloodEvent represents a recorded flood incident (government or news-sourced).
type FloodEvent struct {
	ID       int64     `db:"id"`
	Lat      float64   `db:"lat"`
	Lng      float64   `db:"lng"`
	Date     time.Time `db:"date"`
	Source   string    `db:"source"` // "government" | "news"
	Severity string    `db:"severity"`
}

// FloodZone is a polygon area with a risk classification.
type FloodZone struct {
	ID        int64  `db:"id"`
	Polygon   string `db:"polygon"` // PostGIS geometry
	RiskLevel string `db:"risk_level"`
}

// InaRiskZone is a BNPB flood risk polygon.
type InaRiskZone struct {
	ID        int64   `db:"id"`
	Polygon   string  `db:"polygon"`
	RiskScore float64 `db:"risk_score"`
}
