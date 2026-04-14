package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	arcgisBase = "https://gis.bnpb.go.id/server/rest/services/inarisk"
	pageSize   = 500
)

// BBox is a geographic bounding box used to filter features from the service.
type BBox struct {
	MinLng, MinLat, MaxLng, MaxLat float64
}

// JabodetabekBBox covers the Greater Jakarta metropolitan area.
var JabodetabekBBox = BBox{
	MinLng: 106.4, MinLat: -6.7,
	MaxLng: 107.2, MaxLat: -5.9,
}

// InaRiskImporter reads flood risk zone polygons from BNPB's InaRISK ArcGIS
// REST service and upserts them into the inarisk_zones table.
type InaRiskImporter struct {
	db     *pgxpool.Pool
	client *http.Client
}

func NewInaRiskImporter(db *pgxpool.Pool) *InaRiskImporter {
	return &InaRiskImporter{
		db:     db,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// ---------------------------------------------------------------------------
// Layer registry
// ---------------------------------------------------------------------------

type layerConfig struct {
	RiskType    string // bahaya | rentan | risiko | kapasitas
	DisplayName string
	ServiceName string // sub-path under arcgisBase
	LayerID     int    // MapServer sub-layer (usually 0)
}

// floodLayers lists the four flood risk dimensions from BNPB InaRISK.
// ServiceName must match the ArcGIS REST service directory exactly.
var floodLayers = []layerConfig{
	{
		RiskType:    "bahaya",
		DisplayName: "Bahaya Banjir",
		ServiceName: "layer_bahaya_banjir_30",
		LayerID:     0,
	},
	{
		RiskType:    "rentan",
		DisplayName: "Kerentanan Banjir",
		ServiceName: "layer_kerentanan_banjir",
		LayerID:     0,
	},
	{
		RiskType:    "risiko",
		DisplayName: "Risiko Banjir",
		ServiceName: "layer_risiko_banjir_proyeksi_JBTBPJ",
		LayerID:     0,
	},
	{
		RiskType:    "kapasitas",
		DisplayName: "Kapasitas Banjir",
		ServiceName: "layer_peta_kapasitas",
		LayerID:     0,
	},
}

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

// ImportResult summarises one layer's import run.
type ImportResult struct {
	RiskType string
	Inserted int
	Updated  int
	Skipped  int
	Error    error
}

// ImportAll imports all four flood risk dimensions for the given bounding box.
// Each layer is imported independently; a failure in one does not stop others.
func (imp *InaRiskImporter) ImportAll(ctx context.Context, bbox BBox) []ImportResult {
	results := make([]ImportResult, 0, len(floodLayers))
	for _, layer := range floodLayers {
		res := imp.importLayer(ctx, layer, bbox)
		results = append(results, res)
		if res.Error != nil {
			slog.Error("inarisk import failed",
				"risk_type", res.RiskType,
				"error", res.Error,
			)
		} else {
			slog.Info("inarisk import done",
				"risk_type", res.RiskType,
				"inserted", res.Inserted,
				"updated", res.Updated,
				"skipped", res.Skipped,
			)
		}
	}
	return results
}

// ---------------------------------------------------------------------------
// Legend
// ---------------------------------------------------------------------------

type arcgisLegend struct {
	Layers []struct {
		LayerID int `json:"layerId"`
		Legend  []struct {
			Label string `json:"label"`
		} `json:"legend"`
	} `json:"layers"`
}

// fetchLegend returns ordered class labels from the layer legend endpoint.
// Labels are used to map string risk classes → numeric scores when no
// numeric score field is present in the feature attributes.
func (imp *InaRiskImporter) fetchLegend(ctx context.Context, cfg layerConfig) ([]string, error) {
	u := fmt.Sprintf("%s/%s/MapServer/legend?f=json", arcgisBase, cfg.ServiceName)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)

	slog.Info("inarisk link request: ", u)

	resp, err := imp.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("legend request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == 499 {
		return nil, fmt.Errorf("legend endpoint requires authentication (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("legend endpoint returned HTTP %d", resp.StatusCode)
	}

	var body arcgisLegend
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode legend: %w", err)
	}

	for _, l := range body.Layers {
		if l.LayerID == cfg.LayerID {
			labels := make([]string, 0, len(l.Legend))
			for _, item := range l.Legend {
				if item.Label != "" {
					labels = append(labels, item.Label)
				}
			}
			return labels, nil
		}
	}
	return nil, nil // no legend found for this layer — non-fatal
}

// ---------------------------------------------------------------------------
// Feature query
// ---------------------------------------------------------------------------

type geojsonFC struct {
	Features              []geojsonFeature `json:"features"`
	ExceededTransferLimit bool             `json:"exceededTransferLimit"`
}

type geojsonFeature struct {
	Geometry   json.RawMessage        `json:"geometry"`
	Properties map[string]interface{} `json:"properties"`
}

// fetchPage retrieves one page of GeoJSON features within bbox.
func (imp *InaRiskImporter) fetchPage(ctx context.Context, cfg layerConfig, bbox BBox, offset int) (*geojsonFC, error) {
	baseURL := fmt.Sprintf("%s/%s/MapServer/%d/query", arcgisBase, cfg.ServiceName, cfg.LayerID)

	params := url.Values{}
	params.Set("where", "1=1")
	params.Set("outFields", "*")
	params.Set("returnGeometry", "true")
	params.Set("outSR", "4326")
	params.Set("f", "geojson")
	params.Set("geometry", fmt.Sprintf("%f,%f,%f,%f", bbox.MinLng, bbox.MinLat, bbox.MaxLng, bbox.MaxLat))
	params.Set("geometryType", "esriGeometryEnvelope")
	params.Set("spatialRel", "esriSpatialRelIntersects")
	params.Set("resultOffset", fmt.Sprintf("%d", offset))
	params.Set("resultRecordCount", fmt.Sprintf("%d", pageSize))

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"?"+params.Encode(), nil)

	resp, err := imp.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == 499 {
		return nil, fmt.Errorf("query endpoint requires authentication (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("query endpoint returned HTTP %d", resp.StatusCode)
	}

	// ArcGIS may return an error object instead of a FeatureCollection.
	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if err := checkArcgisError(raw); err != nil {
		return nil, err
	}

	var fc geojsonFC
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil, fmt.Errorf("unmarshal feature collection: %w", err)
	}
	return &fc, nil
}

// checkArcgisError returns an error if the JSON contains an ArcGIS error object.
func checkArcgisError(raw json.RawMessage) error {
	var errBody struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err == nil && errBody.Error != nil {
		return fmt.Errorf("arcgis error %d: %s", errBody.Error.Code, errBody.Error.Message)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Score extraction
// ---------------------------------------------------------------------------

// numericScoreFields lists attribute fields that may contain a 0–1 or 0–100
// normalized risk index, in order of preference.
var numericScoreFields = []string{
	"SKOR", "INDEKS", "NILAI", "SCORE", "INDEX", "RISK_SCORE", "INDEKS_RISIKO",
	"INDEKS_BAHAYA", "INDEKS_RENTAN", "INDEKS_KAPASITAS",
	"KELAS_RISIKO", // sometimes stored as 1/2/3 int
}

// classLabelFields lists attribute fields that may contain a class label string.
var classLabelFields = []string{
	"KELAS", "TINGKAT", "KATEGORI", "CLASS", "RISK_CLASS", "LABEL",
	"KELAS_RISIKO", "KELAS_BAHAYA", "KLS_RISIKO",
}

// extractScore returns (risk_score 0–100, class_label) from feature properties.
func extractScore(props map[string]interface{}) (score float64, class string) {
	// 1. Try numeric score fields.
	for _, field := range numericScoreFields {
		v, ok := props[field]
		if !ok {
			// Case-insensitive fallback
			for k, val := range props {
				if strings.EqualFold(k, field) {
					v, ok = val, true
					break
				}
			}
		}
		if !ok {
			continue
		}
		if f, ok := toFloat64(v); ok {
			if f >= 0 && f <= 1 {
				return f * 100, ""
			}
			if f > 1 && f <= 100 {
				return f, ""
			}
		}
	}

	// 2. Try class label fields.
	for _, field := range classLabelFields {
		v, ok := props[field]
		if !ok {
			for k, val := range props {
				if strings.EqualFold(k, field) {
					v, ok = val, true
					break
				}
			}
		}
		if !ok {
			continue
		}
		if s, ok := v.(string); ok && s != "" {
			return classLabelToScore(s), s
		}
		// Integer class (1=Rendah, 2=Sedang, 3=Tinggi)
		if f, ok := toFloat64(v); ok {
			switch int(f) {
			case 1:
				return 25, "Rendah"
			case 2:
				return 50, "Sedang"
			case 3:
				return 75, "Tinggi"
			case 4:
				return 90, "Sangat Tinggi"
			}
		}
	}

	return 50, "Tidak Diketahui"
}

// classLabelToScore converts Indonesian risk class labels to a 0–100 score.
func classLabelToScore(class string) float64 {
	lower := strings.ToLower(strings.TrimSpace(class))
	switch {
	case strings.Contains(lower, "sangat tinggi"):
		return 90
	case strings.Contains(lower, "tinggi"):
		return 70
	case strings.Contains(lower, "sedang") || strings.Contains(lower, "menengah"):
		return 50
	case strings.Contains(lower, "sangat rendah"):
		return 10
	case strings.Contains(lower, "rendah"):
		return 30
	default:
		return 50
	}
}

func toFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}

// objectID returns the ArcGIS OBJECTID from feature properties as a string.
func objectID(props map[string]interface{}) string {
	for _, field := range []string{"OBJECTID", "FID", "objectid", "fid", "OID"} {
		if v, ok := props[field]; ok {
			if f, ok := toFloat64(v); ok {
				return fmt.Sprintf("%.0f", f)
			}
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// Import a single layer
// ---------------------------------------------------------------------------

func (imp *InaRiskImporter) importLayer(ctx context.Context, cfg layerConfig, bbox BBox) ImportResult {
	res := ImportResult{RiskType: cfg.RiskType}

	slog.Info("inarisk: fetching legend", "risk_type", cfg.RiskType, "service", cfg.ServiceName)
	labels, err := imp.fetchLegend(ctx, cfg)
	if err != nil {
		slog.Warn("inarisk: legend unavailable (continuing)", "risk_type", cfg.RiskType, "error", err)
	} else {
		slog.Info("inarisk: legend classes", "risk_type", cfg.RiskType, "labels", labels)
	}

	offset := 0
	for {
		slog.Info("inarisk: fetching features",
			"risk_type", cfg.RiskType,
			"offset", offset,
			"page_size", pageSize,
		)

		fc, err := imp.fetchPage(ctx, cfg, bbox, offset)
		if err != nil {
			if offset == 0 {
				// First request failed — the API is unavailable.
				// Attempt to recover data from the official BNPB PDF.
				slog.Warn("inarisk: API call failed, falling back to PDF",
					"risk_type", cfg.RiskType, "error", err)
				return imp.importFromPDF(ctx, cfg)
			}
			res.Error = fmt.Errorf("fetch page offset=%d: %w", offset, err)
			return res
		}

		for _, feat := range fc.Features {
			if feat.Geometry == nil || string(feat.Geometry) == "null" {
				res.Skipped++
				continue
			}

			score, class := extractScore(feat.Properties)
			oid := objectID(feat.Properties)
			sourceID := ""
			if oid != "" {
				sourceID = cfg.ServiceName + ":" + oid
			}

			ins, upd, err := imp.upsert(ctx, feat.Geometry, score, class, cfg.RiskType, sourceID)
			if err != nil {
				slog.Warn("inarisk: upsert failed", "source_id", sourceID, "error", err)
				res.Skipped++
				continue
			}
			res.Inserted += ins
			res.Updated += upd
		}

		if !fc.ExceededTransferLimit || len(fc.Features) == 0 {
			break
		}
		offset += pageSize
	}

	return res
}

// ---------------------------------------------------------------------------
// Database upsert
// ---------------------------------------------------------------------------

func (imp *InaRiskImporter) upsert(
	ctx context.Context,
	geomJSON json.RawMessage,
	score float64,
	class, riskType, sourceID string,
) (inserted, updated int, err error) {
	const q = `
		INSERT INTO inarisk_zones (polygon, risk_score, risk_type, risk_class, source_id)
		VALUES (
			ST_GeomFromGeoJSON($1),
			$2, $3, $4,
			NULLIF($5, '')
		)
		ON CONFLICT (source_id) WHERE source_id IS NOT NULL
		DO UPDATE SET
			polygon    = EXCLUDED.polygon,
			risk_score = EXCLUDED.risk_score,
			risk_class = EXCLUDED.risk_class
		RETURNING (xmax = 0) AS was_inserted
	`

	var wasInserted bool
	err = imp.db.QueryRow(ctx, q,
		string(geomJSON), score, riskType, nullIfEmpty(class), sourceID,
	).Scan(&wasInserted)
	if err != nil {
		return 0, 0, err
	}
	if wasInserted {
		return 1, 0, nil
	}
	return 0, 1, nil
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
