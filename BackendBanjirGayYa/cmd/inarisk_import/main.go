// inarisk_import is a one-shot CLI tool that fetches flood risk zone polygons
// from BNPB's InaRISK ArcGIS REST service and upserts them into inarisk_zones.
//
// Usage:
//
//	DATABASE_URL=postgres://... go run ./cmd/inarisk_import
//	DATABASE_URL=postgres://... go run ./cmd/inarisk_import -risk bahaya
//	DATABASE_URL=postgres://... go run ./cmd/inarisk_import -bbox "106.4,-6.7,107.2,-5.9"
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	appdb "github.com/banjirGaYa/backend/internal/db"
	"github.com/banjirGaYa/backend/internal/services"
	"github.com/banjirGaYa/backend/pkg/config"
)

func main() {
	riskFilter := flag.String("risk", "", "import only this risk type: bahaya|rentan|risiko|kapasitas (default: all)")
	bboxFlag := flag.String("bbox", "", "bounding box as minLng,minLat,maxLng,maxLat (default: Jabodetabek)")
	flag.Parse()

	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL must be set")
	}

	pool, err := appdb.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	bbox := services.JabodetabekBBox
	if *bboxFlag != "" {
		bbox, err = parseBBox(*bboxFlag)
		if err != nil {
			log.Fatalf("invalid -bbox: %v", err)
		}
	}

	slog.Info("inarisk_import starting",
		"risk_filter", *riskFilter,
		"bbox", fmt.Sprintf("%.4f,%.4f,%.4f,%.4f", bbox.MinLng, bbox.MinLat, bbox.MaxLng, bbox.MaxLat),
	)

	importer := services.NewInaRiskImporter(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	results := importer.ImportAll(ctx, bbox)

	// Filter results if -risk flag was set.
	var totalInserted, totalUpdated, totalSkipped int
	exitCode := 0
	for _, r := range results {
		if *riskFilter != "" && r.RiskType != *riskFilter {
			continue
		}
		if r.Error != nil {
			slog.Error("layer failed", "risk_type", r.RiskType, "error", r.Error)
			exitCode = 1
			continue
		}
		totalInserted += r.Inserted
		totalUpdated += r.Updated
		totalSkipped += r.Skipped

		fmt.Printf("[%s] inserted=%d  updated=%d  skipped=%d\n",
			r.RiskType, r.Inserted, r.Updated, r.Skipped)
	}

	fmt.Printf("\nTotal: inserted=%d  updated=%d  skipped=%d\n",
		totalInserted, totalUpdated, totalSkipped)

	os.Exit(exitCode)
}

func parseBBox(s string) (services.BBox, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return services.BBox{}, fmt.Errorf("expected 4 comma-separated values, got %d", len(parts))
	}
	vals := make([]float64, 4)
	for i, p := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return services.BBox{}, fmt.Errorf("part %d: %w", i, err)
		}
		vals[i] = f
	}
	return services.BBox{MinLng: vals[0], MinLat: vals[1], MaxLng: vals[2], MaxLat: vals[3]}, nil
}
