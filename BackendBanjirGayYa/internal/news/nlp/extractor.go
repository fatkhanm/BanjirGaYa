// Package nlp provides location extraction for Jabodetabek flood news.
//
// Design for future ML upgrade:
//   - LocationExtractor is the interface. Swap out RuleBasedExtractor for an
//     ML-backed implementation without changing any caller.
//   - ExtractedLocation.Confidence carries a probability-like score so
//     downstream code can filter by quality threshold regardless of backend.
//   - Method() lets the pipeline log which extractor produced each result,
//     making A/B testing between rule-based and ML straightforward.
package nlp

import (
	"strings"
	"unicode"
)

// ---------------------------------------------------------------------------
// Public interface — stable contract for callers and future ML implementations
// ---------------------------------------------------------------------------

// LocationExtractor extracts Jabodetabek administrative areas from free text.
//
// To upgrade to ML:
//  1. Create a new struct (e.g. BERTExtractor) that loads a model.
//  2. Implement Extract() and Method() on it.
//  3. Pass it to news.NewPipeline() instead of NewRuleBasedExtractor().
type LocationExtractor interface {
	Extract(text string) []ExtractedLocation
	Method() string
}

// ExtractedLocation is one administrative area found in a piece of text.
type ExtractedLocation struct {
	City       string  // broad city: "Jakarta" | "Bogor" | "Depok" | "Tangerang" | "Bekasi"
	SubCity    string  // e.g., "Jakarta Selatan", "Tangerang Selatan"
	Kecamatan  string  // kecamatan name, empty if not detected
	Kelurahan  string  // kelurahan name, empty if not detected
	Confidence float64 // 0.0–1.0 (rule: heuristic; ML: model probability)
	Source     string  // text fragment that triggered the match
	GeoQuery   string  // ready-to-use Nominatim query string
}

// ---------------------------------------------------------------------------
// Rule-based implementation
// ---------------------------------------------------------------------------

// RuleBasedExtractor matches location names using a keyword lookup table.
// It is intentionally simple and transparent so results are debuggable.
type RuleBasedExtractor struct {
	// normalizedIndex maps lowercase location alias → KnownArea
	normalizedIndex map[string]KnownArea
	// floodKwSet is a set of lowercase flood-related keywords
	floodKwSet map[string]struct{}
}

// NewRuleBasedExtractor builds an extractor from the master Jabodetabek table.
func NewRuleBasedExtractor() *RuleBasedExtractor {
	idx := make(map[string]KnownArea)
	for _, area := range AllAreas() {
		// Index the canonical Name (lowercase)
		idx[strings.ToLower(area.Name)] = area
		// Index all aliases
		for _, alias := range area.Aliases {
			idx[strings.ToLower(alias)] = area
		}
	}

	kwSet := make(map[string]struct{}, len(FloodKeywords))
	for _, kw := range FloodKeywords {
		kwSet[kw] = struct{}{}
	}

	return &RuleBasedExtractor{
		normalizedIndex: idx,
		floodKwSet:      kwSet,
	}
}

func (r *RuleBasedExtractor) Method() string { return "rule_based" }

// Extract runs the rule-based pipeline on a piece of text.
//
// Strategy:
//  1. Pre-scan for flood keywords to confirm the article is about flooding.
//  2. Use sliding n-gram windows (1–4 words) to find location names.
//  3. Score each hit by (a) admin level specificity and (b) flood keyword proximity.
//  4. De-duplicate: keep only the most specific match per city.
func (r *RuleBasedExtractor) Extract(text string) []ExtractedLocation {
	norm := normalizeText(text)

	// Step 1 — check flood context (boosts confidence)
	hasFloodContext := r.hasFloodKeyword(norm)

	// Step 2 — n-gram sliding window
	tokens := tokenize(norm)
	hits := r.scanNgrams(tokens, norm)

	// Step 3 — score and deduplicate per city
	best := make(map[string]ExtractedLocation) // city → best match
	for _, loc := range hits {
		loc.Confidence = r.score(loc, hasFloodContext)

		key := loc.City
		if existing, ok := best[key]; !ok || loc.Confidence > existing.Confidence {
			best[key] = loc
		}
	}

	results := make([]ExtractedLocation, 0, len(best))
	for _, v := range best {
		results = append(results, v)
	}
	return results
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

func (r *RuleBasedExtractor) hasFloodKeyword(normText string) bool {
	for kw := range r.floodKwSet {
		if strings.Contains(normText, kw) {
			return true
		}
	}
	return false
}

// scanNgrams slides windows of 1–4 tokens over the text looking for known names.
func (r *RuleBasedExtractor) scanNgrams(tokens []string, fullText string) []ExtractedLocation {
	var results []ExtractedLocation
	seen := make(map[string]bool) // avoid reporting the same area twice

	for i := range tokens {
		for n := 4; n >= 1; n-- { // try longest match first
			if i+n > len(tokens) {
				continue
			}
			candidate := strings.Join(tokens[i:i+n], " ")
			area, ok := r.normalizedIndex[candidate]
			if !ok {
				continue
			}
			key := area.City + "|" + area.Kecamatan + "|" + area.Kelurahan
			if seen[key] {
				continue
			}
			seen[key] = true

			// Find the nearest flood keyword distance (in chars) for confidence
			results = append(results, ExtractedLocation{
				City:      area.City,
				SubCity:   area.SubCity,
				Kecamatan: area.Kecamatan,
				Kelurahan: area.Kelurahan,
				Source:    candidate,
				GeoQuery:  area.GeoQuery,
			})
			break // longest match wins; skip shorter overlapping ngrams
		}
	}

	// Also scan for explicit "Kecamatan X" / "Kelurahan X" patterns
	results = append(results, r.scanAdminPatterns(fullText)...)

	return results
}

// scanAdminPatterns looks for "Kecamatan <name>" and "Kelurahan <name>" in text.
func (r *RuleBasedExtractor) scanAdminPatterns(text string) []ExtractedLocation {
	var results []ExtractedLocation
	patterns := []struct {
		prefix string
		isKel  bool
	}{
		{"kecamatan ", false},
		{"kelurahan ", true},
		{"kawasan ", false},
	}

	for _, p := range patterns {
		idx := 0
		for {
			pos := strings.Index(text[idx:], p.prefix)
			if pos < 0 {
				break
			}
			pos += idx
			idx = pos + 1

			// Extract the word(s) after the prefix (up to 4 tokens)
			rest := strings.TrimSpace(text[pos+len(p.prefix):])
			restTokens := strings.Fields(rest)
			if len(restTokens) == 0 {
				continue
			}

			for n := 4; n >= 1; n-- {
				if n > len(restTokens) {
					continue
				}
				candidate := strings.Join(restTokens[:n], " ")
				candidate = strings.ToLower(candidate)
				area, ok := r.normalizedIndex[candidate]
				if !ok {
					continue
				}
				loc := ExtractedLocation{
					City:      area.City,
					SubCity:   area.SubCity,
					Kecamatan: area.Kecamatan,
					Kelurahan: area.Kelurahan,
					Source:    p.prefix + candidate,
					GeoQuery:  area.GeoQuery,
				}
				if p.isKel && loc.Kelurahan != "" {
					loc.Confidence = 0.95 // explicit "Kelurahan X" → high
				} else {
					loc.Confidence = 0.90 // explicit "Kecamatan X" → high
				}
				results = append(results, loc)
				break
			}
		}
	}
	return results
}

// score assigns a confidence value based on admin level and flood context.
func (r *RuleBasedExtractor) score(loc ExtractedLocation, floodContext bool) float64 {
	var base float64
	switch {
	case loc.Kelurahan != "":
		base = 0.85
	case loc.Kecamatan != "":
		base = 0.75
	default:
		base = 0.60
	}

	if floodContext {
		base += 0.10
	}

	// explicit confidence already set by scanAdminPatterns — keep the higher value
	if loc.Confidence > 0 && loc.Confidence > base {
		return loc.Confidence
	}
	if base > 1.0 {
		return 1.0
	}
	return base
}

// ---------------------------------------------------------------------------
// Text normalization
// ---------------------------------------------------------------------------

// normalizeText lowercases text and replaces punctuation with spaces,
// preserving multi-word location names.
func normalizeText(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	prev := ' '
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' {
			b.WriteRune(r)
			prev = r
		} else {
			if prev != ' ' {
				b.WriteRune(' ')
			}
			prev = ' '
		}
	}
	return strings.TrimSpace(b.String())
}

// tokenize splits normalized text into a slice of words.
func tokenize(norm string) []string {
	return strings.Fields(norm)
}
