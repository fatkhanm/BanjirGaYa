// Package news implements the full news ingestion pipeline:
//
//	NewsAPI → Article Scraping → NLP Location Extraction → Geocoding → PostGIS
package news

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/banjirGaYa/backend/internal/news/nlp"
	"github.com/banjirGaYa/backend/internal/services"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PipelineConfig controls the pipeline behaviour.
type PipelineConfig struct {
	// LookbackDays: how many days of articles to fetch from NewsAPI.
	LookbackDays int
	// MinConfidence: skip extracted locations below this threshold.
	MinConfidence float64
	// ScrapeDelay: pause between scrape requests (Nominatim rate-limit is 1 req/s).
	ScrapeDelay time.Duration
	// GeocodeDelay: pause between Nominatim geocoding calls.
	GeocodeDelay time.Duration
}

// DefaultPipelineConfig returns safe defaults that respect rate limits.
func DefaultPipelineConfig() PipelineConfig {
	return PipelineConfig{
		LookbackDays:  3,
		MinConfidence: 0.60,
		ScrapeDelay:   1500 * time.Millisecond,
		GeocodeDelay:  1200 * time.Millisecond, // Nominatim: max 1 req/s
	}
}

// Pipeline orchestrates all stages of news ingestion.
type Pipeline struct {
	db        *pgxpool.Pool
	newsAPI   *NewsAPIClient
	scraper   *Scraper
	extractor nlp.LocationExtractor
	cfg       PipelineConfig
}

// NewPipeline wires up the pipeline.
// extractor is injected so callers can swap in an ML implementation later.
func NewPipeline(db *pgxpool.Pool, newsAPIKey string, extractor nlp.LocationExtractor, cfg PipelineConfig) *Pipeline {
	if extractor == nil {
		extractor = nlp.NewRuleBasedExtractor()
	}
	return &Pipeline{
		db:        db,
		newsAPI:   NewNewsAPIClient(newsAPIKey),
		scraper:   NewScraper(),
		extractor: extractor,
		cfg:       cfg,
	}
}

// RunResult summarises one pipeline execution.
type RunResult struct {
	ArticlesFetched  int
	ArticlesSkipped  int // already in DB
	ArticlesScraped  int
	LocationsFound   int
	FloodEventsAdded int
	Errors           []string
}

// Run executes the full pipeline and returns a summary.
func (p *Pipeline) Run(ctx context.Context) (RunResult, error) {
	var result RunResult

	// ── Stage 1: NewsAPI ──────────────────────────────────────────────────────
	log.Println("[news] fetching articles from NewsAPI...")
	articles, err := p.newsAPI.FetchFloodArticles(p.cfg.LookbackDays)
	if err != nil {
		return result, fmt.Errorf("newsapi fetch: %w", err)
	}
	result.ArticlesFetched = len(articles)
	log.Printf("[news] fetched %d articles", len(articles))

	for _, article := range articles {
		if ctx.Err() != nil {
			break
		}
		added, err := p.processArticle(ctx, article)
		if err != nil {
			if err == errAlreadyProcessed {
				result.ArticlesSkipped++
				continue
			}
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", article.URL, err))
			continue
		}
		result.ArticlesScraped++
		result.FloodEventsAdded += added
		if added > 0 {
			result.LocationsFound += added
		}
	}

	log.Printf("[news] done. scraped=%d events_added=%d skipped=%d errors=%d",
		result.ArticlesScraped, result.FloodEventsAdded, result.ArticlesSkipped, len(result.Errors))
	return result, nil
}

var errAlreadyProcessed = fmt.Errorf("already processed")

// processArticle handles one article through all pipeline stages.
// Returns the number of flood_events inserted.
func (p *Pipeline) processArticle(ctx context.Context, article NewsAPIArticle) (int, error) {
	// ── Deduplication ─────────────────────────────────────────────────────────
	exists, err := p.articleExists(ctx, article.URL)
	if err != nil {
		return 0, fmt.Errorf("dedup check: %w", err)
	}
	if exists {
		return 0, errAlreadyProcessed
	}

	// ── Stage 2: Scrape ───────────────────────────────────────────────────────
	time.Sleep(p.cfg.ScrapeDelay)
	scraped, scrapeErr := p.scraper.Scrape(article.URL)
	if scrapeErr != nil {
		log.Printf("[news] scrape error (%s): %v — using metadata only", article.URL, scrapeErr)
		// Fall back to title + description for NLP
		scraped.Title = article.Title
		scraped.Content = article.Description
		scraped.Source = article.Source
	}

	// Combine title + content for richer NLP input
	fullText := article.Title + " " + scraped.Title + " " + scraped.Content

	// ── Stage 3: NLP extraction ───────────────────────────────────────────────
	locations := p.extractor.Extract(fullText)
	log.Printf("[news] article %q → %d location(s) (method=%s)", article.Title, len(locations), p.extractor.Method())

	// ── Store article record ──────────────────────────────────────────────────
	locsJSON, _ := json.Marshal(locations)
	articleID, err := p.insertArticle(ctx, article, scraped, locsJSON)
	if err != nil {
		return 0, fmt.Errorf("insert article: %w", err)
	}

	// ── Stage 4+5: Geocode → store flood events ───────────────────────────────
	eventsAdded := 0
	for _, loc := range locations {
		if loc.Confidence < p.cfg.MinConfidence {
			log.Printf("[news] skipping low-confidence location %q (%.2f)", loc.Source, loc.Confidence)
			continue
		}

		time.Sleep(p.cfg.GeocodeDelay)
		geo, geoErr := services.GeocodeAddress(loc.GeoQuery)
		if geoErr != nil {
			log.Printf("[news] geocode failed for %q: %v", loc.GeoQuery, geoErr)
			continue
		}

		severity := "low" // default; can be upgraded by ML/regex on water depth mentions
		if err := p.insertFloodEvent(ctx, geo.Lat, geo.Lng, article.PublishedAt, severity); err != nil {
			log.Printf("[news] insert flood_event failed: %v", err)
			continue
		}
		eventsAdded++
		log.Printf("[news] flood event stored: %s (%.5f,%.5f)", loc.GeoQuery, geo.Lat, geo.Lng)
	}

	// Mark article as processed
	if err := p.markProcessed(ctx, articleID, eventsAdded); err != nil {
		log.Printf("[news] mark processed failed for article %d: %v", articleID, err)
	}

	return eventsAdded, nil
}

// ---------------------------------------------------------------------------
// Database helpers
// ---------------------------------------------------------------------------

func (p *Pipeline) articleExists(ctx context.Context, articleURL string) (bool, error) {
	var exists bool
	err := p.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM news_articles WHERE url = $1)`,
		articleURL,
	).Scan(&exists)
	return exists, err
}

func (p *Pipeline) insertArticle(ctx context.Context, a NewsAPIArticle, s ScrapedArticle, locsJSON []byte) (int64, error) {
	source := s.Source
	if source == "" || source == "unknown" {
		source = a.Source
	}

	var id int64
	err := p.db.QueryRow(ctx, `
		INSERT INTO news_articles (url, title, source, published_at, content, extracted_locations)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (url) DO UPDATE
			SET content = EXCLUDED.content,
			    extracted_locations = EXCLUDED.extracted_locations
		RETURNING id
	`, a.URL, a.Title, source, nullTime(a.PublishedAt), s.Content, locsJSON).Scan(&id)
	return id, err
}

func (p *Pipeline) insertFloodEvent(ctx context.Context, lat, lng float64, eventTime time.Time, severity string) error {
	if eventTime.IsZero() {
		eventTime = time.Now()
	}
	_, err := p.db.Exec(ctx, `
		INSERT INTO flood_events (lat, lng, date, source, severity)
		VALUES ($1, $2, $3, 'news', $4)
	`, lat, lng, eventTime, severity)
	return err
}

func (p *Pipeline) markProcessed(ctx context.Context, articleID int64, eventsAdded int) error {
	_, err := p.db.Exec(ctx, `
		UPDATE news_articles
		SET processed = TRUE, flood_events_count = $1
		WHERE id = $2
	`, eventsAdded, articleID)
	return err
}

// nullTime returns nil when t is zero (maps to SQL NULL).
func nullTime(t time.Time) interface{} {
	if t.IsZero() {
		return nil
	}
	return t
}
