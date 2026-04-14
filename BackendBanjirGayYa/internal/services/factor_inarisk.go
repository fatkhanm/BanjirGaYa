package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Evaluate looks up the BNPB InaRISK 'risiko' (composite risk) zone containing
// the point. Falls back to any risk_type if no 'risiko' zone is found.
// Returns score 0 (not an error) when the point is outside all known zones.
func (f *InaRiskFactor) Evaluate(lat, lng float64) (float64, string, error) {
	if f.db == nil {
		return 0, "", fmt.Errorf("database not connected")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var score float64
	var class, riskType string

	err := f.db.QueryRow(ctx, `
		SELECT risk_score, COALESCE(risk_class, ''), risk_type
		FROM inarisk_zones
		WHERE ST_Within(
			ST_SetSRID(ST_MakePoint($1, $2), 4326),
			polygon
		)
		ORDER BY (risk_type = 'risiko') DESC, risk_score DESC
		LIMIT 1
	`, lng, lat).Scan(&score, &class, &riskType)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "location is outside all InaRISK flood zones", nil
	}
	if err != nil {
		return 0, "", fmt.Errorf("query inarisk_zones: %w", err)
	}

	desc := fmt.Sprintf("InaRISK %s score: %.1f/100", riskType, score)
	if class != "" {
		desc += fmt.Sprintf(" (%s)", class)
	}
	return score, desc, nil
}
