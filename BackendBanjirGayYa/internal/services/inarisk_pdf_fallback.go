package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
)

// pdfFallbackURLs maps risk_type to the official BNPB InaRISK PDF.
// Only the three risk types with published PDFs are listed; "kapasitas" has none.
var pdfFallbackURLs = map[string]string{
	"bahaya": "https://inarisk.bnpb.go.id/pdf/INDONESIA/bahaya_banjir_INDONESIA.pdf",
	"rentan": "https://inarisk.bnpb.go.id/pdf/INDONESIA/kerentanan_banjir_INDONESIA.pdf",
	"risiko": "https://inarisk.bnpb.go.id/pdf/INDONESIA/risiko_banjir_INDONESIA.pdf",
}

// jabodetabekDistrict pairs a district name and keyword list with its approximate
// bounding box. These boxes are used to create placeholder polygons when the
// ArcGIS API is unavailable and we must fall back to the BNPB PDF.
type jabodetabekDistrict struct {
	Name               string
	Keywords           []string // lower-case substrings to match in PDF text
	MinLng, MinLat     float64
	MaxLng, MaxLat     float64
}

// jabodetabekDistricts enumerates every Jabodetabek administrative unit.
var jabodetabekDistricts = []jabodetabekDistrict{
	{
		Name:     "Jakarta Pusat",
		Keywords: []string{"jakarta pusat", "jakpus"},
		MinLng: 106.808, MinLat: -6.214, MaxLng: 106.862, MaxLat: -6.160,
	},
	{
		Name:     "Jakarta Utara",
		Keywords: []string{"jakarta utara", "jakut"},
		MinLng: 106.728, MinLat: -6.161, MaxLng: 106.972, MaxLat: -6.090,
	},
	{
		Name:     "Jakarta Barat",
		Keywords: []string{"jakarta barat", "jakbar"},
		MinLng: 106.689, MinLat: -6.244, MaxLng: 106.824, MaxLat: -6.102,
	},
	{
		Name:     "Jakarta Selatan",
		Keywords: []string{"jakarta selatan", "jaksel"},
		MinLng: 106.754, MinLat: -6.380, MaxLng: 106.903, MaxLat: -6.207,
	},
	{
		Name:     "Jakarta Timur",
		Keywords: []string{"jakarta timur", "jaktim"},
		MinLng: 106.836, MinLat: -6.348, MaxLng: 106.992, MaxLat: -6.100,
	},
	{
		Name:     "Kepulauan Seribu",
		Keywords: []string{"kepulauan seribu", "kep. seribu", "kep seribu"},
		MinLng: 106.400, MinLat: -6.100, MaxLng: 106.730, MaxLat: -5.900,
	},
	{
		Name:     "Kota Bogor",
		Keywords: []string{"kota bogor"},
		MinLng: 106.722, MinLat: -6.657, MaxLng: 106.878, MaxLat: -6.524,
	},
	{
		Name:     "Kabupaten Bogor",
		Keywords: []string{"kab. bogor", "kabupaten bogor", "kab bogor"},
		MinLng: 106.350, MinLat: -6.758, MaxLng: 107.180, MaxLat: -6.168,
	},
	{
		Name:     "Kota Depok",
		Keywords: []string{"kota depok", "depok"},
		MinLng: 106.722, MinLat: -6.473, MaxLng: 106.899, MaxLat: -6.325,
	},
	{
		Name:     "Kota Tangerang",
		Keywords: []string{"kota tangerang"},
		MinLng: 106.580, MinLat: -6.271, MaxLng: 106.773, MaxLat: -6.127,
	},
	{
		Name:     "Kabupaten Tangerang",
		Keywords: []string{"kab. tangerang", "kabupaten tangerang", "kab tangerang"},
		MinLng: 106.452, MinLat: -6.427, MaxLng: 106.808, MaxLat: -6.050,
	},
	{
		Name:     "Tangerang Selatan",
		Keywords: []string{"tangerang selatan", "tangsel", "kota tangerang selatan"},
		MinLng: 106.661, MinLat: -6.400, MaxLng: 106.814, MaxLat: -6.253,
	},
	{
		Name:     "Kota Bekasi",
		Keywords: []string{"kota bekasi"},
		MinLng: 106.942, MinLat: -6.357, MaxLng: 107.034, MaxLat: -6.195,
	},
	{
		Name:     "Kabupaten Bekasi",
		Keywords: []string{"kab. bekasi", "kabupaten bekasi", "kab bekasi"},
		MinLng: 106.924, MinLat: -6.524, MaxLng: 107.214, MaxLat: -6.083,
	},
}

// pdfRiskEntry is a parsed risk level from the PDF.
type pdfRiskEntry struct {
	Score float64
	Class string
}

// importFromPDF is the fallback importer used when the ArcGIS API is unavailable.
// It downloads the official BNPB InaRISK PDF for the given risk type, extracts
// text content, and upserts district-level risk records for every Jabodetabek
// administrative unit using approximate bounding boxes as polygons.
func (imp *InaRiskImporter) importFromPDF(ctx context.Context, cfg layerConfig) ImportResult {
	res := ImportResult{RiskType: cfg.RiskType}

	pdfURL, ok := pdfFallbackURLs[cfg.RiskType]
	if !ok {
		res.Error = fmt.Errorf("no PDF fallback configured for risk type %q", cfg.RiskType)
		return res
	}

	slog.Info("inarisk: API unavailable – fetching PDF fallback",
		"risk_type", cfg.RiskType,
		"url", pdfURL,
	)

	data, err := imp.downloadPDF(ctx, pdfURL)
	if err != nil {
		res.Error = fmt.Errorf("PDF download: %w", err)
		return res
	}

	text, err := extractPDFText(data)
	if err != nil {
		slog.Warn("inarisk: PDF text extraction failed, using defaults",
			"risk_type", cfg.RiskType, "error", err)
		text = ""
	} else {
		slog.Info("inarisk: PDF text extracted",
			"risk_type", cfg.RiskType, "chars", len(text))
	}

	parsed := parseDistrictRisks(text)
	slog.Info("inarisk: district risks parsed from PDF",
		"risk_type", cfg.RiskType, "matched", len(parsed))

	for _, d := range jabodetabekDistricts {
		entry := resolveDistrictRisk(parsed, d)
		geomJSON := bboxPolygonGeoJSON(d.MinLng, d.MinLat, d.MaxLng, d.MaxLat)
		sourceID := "pdf:" + cfg.RiskType + ":" + strings.ReplaceAll(strings.ToLower(d.Name), " ", "_")

		ins, upd, err := imp.upsert(ctx, geomJSON, entry.Score, entry.Class, cfg.RiskType, sourceID)
		if err != nil {
			slog.Warn("inarisk: PDF fallback upsert failed",
				"district", d.Name, "error", err)
			res.Skipped++
			continue
		}
		res.Inserted += ins
		res.Updated += upd
	}

	return res
}

// downloadPDF fetches the PDF at rawURL. A dedicated client with a longer
// timeout is used because PDF files can be tens of megabytes.
func (imp *InaRiskImporter) downloadPDF(ctx context.Context, rawURL string) ([]byte, error) {
	pdfClient := &http.Client{Timeout: 5 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := pdfClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, rawURL)
	}
	return io.ReadAll(resp.Body)
}

// extractPDFText reads all text content from a PDF byte slice using the
// ledongthuc/pdf library. Pages that cannot be parsed are silently skipped.
func extractPDFText(data []byte) (string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("open PDF reader: %w", err)
	}

	var sb strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		content, err := p.GetPlainText(nil)
		if err != nil {
			continue // unreadable page — skip silently
		}
		sb.WriteString(content)
		sb.WriteByte('\n')
	}
	return sb.String(), nil
}

// parseDistrictRisks scans the PDF text for lines that contain both a known
// Jabodetabek district keyword and an Indonesian flood risk class label.
// Returns a map from matched keyword (lower-case) → risk entry.
func parseDistrictRisks(text string) map[string]pdfRiskEntry {
	result := make(map[string]pdfRiskEntry)
	lower := strings.ToLower(text)

	for _, line := range strings.Split(lower, "\n") {
		riskLabel := matchRiskLabel(line)
		if riskLabel == "" {
			continue
		}
		score, class := riskLabelToEntry(riskLabel)

		for _, d := range jabodetabekDistricts {
			for _, kw := range d.Keywords {
				if strings.Contains(line, kw) {
					// Only record the first match per keyword so earlier
					// (more specific) keywords win over shorter ones.
					if _, exists := result[kw]; !exists {
						result[kw] = pdfRiskEntry{Score: score, Class: class}
					}
				}
			}
		}
	}
	return result
}

// matchRiskLabel returns the first Indonesian risk class label found on line,
// or "" if none is present.
func matchRiskLabel(line string) string {
	// Ordered from most-specific to least-specific so "sangat tinggi" is
	// preferred over a bare "tinggi" match.
	for _, label := range []string{
		"sangat tinggi",
		"sangat rendah",
		"tinggi",
		"sedang",
		"rendah",
	} {
		if strings.Contains(line, label) {
			return label
		}
	}
	return ""
}

// resolveDistrictRisk returns the parsed risk entry for district d, or a
// conservative "Sedang" default when the PDF text contained no match.
func resolveDistrictRisk(parsed map[string]pdfRiskEntry, d jabodetabekDistrict) pdfRiskEntry {
	for _, kw := range d.Keywords {
		if e, ok := parsed[kw]; ok {
			return e
		}
	}
	return pdfRiskEntry{Score: 50, Class: "Sedang"}
}

// riskLabelToEntry converts a normalized Indonesian risk label to a numeric
// score (0–100) and canonical class string.
func riskLabelToEntry(label string) (float64, string) {
	switch label {
	case "sangat tinggi":
		return 90, "Sangat Tinggi"
	case "tinggi":
		return 70, "Tinggi"
	case "sedang":
		return 50, "Sedang"
	case "rendah":
		return 30, "Rendah"
	case "sangat rendah":
		return 10, "Sangat Rendah"
	default:
		return 50, "Sedang"
	}
}

// bboxPolygonGeoJSON returns a GeoJSON Polygon that represents the given
// bounding box as a closed rectangular ring (WGS-84 / EPSG:4326).
func bboxPolygonGeoJSON(minLng, minLat, maxLng, maxLat float64) json.RawMessage {
	type polygon struct {
		Type        string           `json:"type"`
		Coordinates [][][2]float64   `json:"coordinates"`
	}
	ring := [][2]float64{
		{minLng, minLat},
		{maxLng, minLat},
		{maxLng, maxLat},
		{minLng, maxLat},
		{minLng, minLat}, // close the ring
	}
	b, _ := json.Marshal(polygon{
		Type:        "Polygon",
		Coordinates: [][][2]float64{ring},
	})
	return b
}
