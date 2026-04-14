// news_ingestion is a CLI tool that runs the flood news ingestion pipeline.
//
// Usage:
//
//	go run ./cmd/news_ingestion              # one-shot run
//	go run ./cmd/news_ingestion -days 7      # look back 7 days
//	go run ./cmd/news_ingestion -dry-run     # NLP only, no DB writes
//
// Intended to be called by a cron job (e.g. every 6 hours):
//
//	0 */6 * * * cd /app && ./news_ingestion >> /var/log/news_ingestion.log 2>&1
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/banjirGaYa/backend/internal/db"
	"github.com/banjirGaYa/backend/internal/news"
	"github.com/banjirGaYa/backend/internal/news/nlp"
	"github.com/banjirGaYa/backend/pkg/config"
)

func main() {
	days := flag.Int("days", 100, "number of days to look back for articles")
	minConf := flag.Float64("min-confidence", 0.60, "minimum NLP confidence threshold (0.0–1.0)")
	dryRun := flag.Bool("dry-run", false, "run NLP only; skip geocoding and DB writes")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Printf("news_ingestion starting (days=%d min_confidence=%.2f dry_run=%v)", *days, *minConf, *dryRun)

	cfg := config.Load()

	if cfg.NewsAPIKey == "" {
		log.Fatal("NEWS_API_KEY is not set — cannot fetch articles")
	}

	// Graceful shutdown on SIGINT / SIGTERM
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// ── Database ──────────────────────────────────────────────────────────────
	if *dryRun {
		log.Println("[dry-run] skipping database connection")
		runDryRun(ctx, cfg, *days, *minConf)
		return
	}

	pool, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connect: %v", err)
	}
	if pool == nil {
		log.Fatal("DATABASE_URL is not set")
	}
	defer pool.Close()
	log.Println("database connected")

	// ── Pipeline ──────────────────────────────────────────────────────────────
	pipelineCfg := news.DefaultPipelineConfig()
	pipelineCfg.LookbackDays = *days
	pipelineCfg.MinConfidence = *minConf

	extractor := nlp.NewRuleBasedExtractor()
	pipeline := news.NewPipeline(pool, cfg.NewsAPIKey, extractor, pipelineCfg)

	start := time.Now()
	result, err := pipeline.Run(ctx)
	elapsed := time.Since(start)

	if err != nil {
		log.Printf("pipeline error: %v", err)
	}

	fmt.Printf("\n=== News Ingestion Summary ===\n")
	fmt.Printf("Duration:          %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("Articles fetched:  %d\n", result.ArticlesFetched)
	fmt.Printf("Articles skipped:  %d (already processed)\n", result.ArticlesSkipped)
	fmt.Printf("Articles scraped:  %d\n", result.ArticlesScraped)
	fmt.Printf("Locations found:   %d\n", result.LocationsFound)
	fmt.Printf("Flood events added:%d\n", result.FloodEventsAdded)
	if len(result.Errors) > 0 {
		fmt.Printf("Errors (%d):\n", len(result.Errors))
		for _, e := range result.Errors {
			fmt.Printf("  - %s\n", e)
		}
	}
}

// runDryRun prints extracted locations without touching the database.
func runDryRun(ctx context.Context, cfg *config.Config, days int, minConf float64) {
	apiClient := news.NewNewsAPIClient(cfg.NewsAPIKey)
	articles, err := apiClient.FetchFloodArticles(days)
	if err != nil {
		log.Fatalf("newsapi: %v", err)
	}

	scraper := news.NewScraper()
	extractor := nlp.NewRuleBasedExtractor()

	fmt.Printf("\n=== DRY RUN — %d articles ===\n\n", len(articles))

	for i, article := range articles {
		if ctx.Err() != nil {
			break
		}
		fmt.Printf("[%d] %s\n    %s\n", i+1, article.Title, article.URL)

		scraped, err := scraper.Scrape(article.URL)
		if err != nil {
			fmt.Printf("    scrape error: %v\n", err)
			scraped.Content = article.Description
		}

		fullText := article.Title + " " + scraped.Content
		locs := extractor.Extract(fullText)

		if len(locs) == 0 {
			fmt.Printf("    no locations extracted\n")
		}
		for _, loc := range locs {
			if loc.Confidence < minConf {
				continue
			}
			fmt.Printf("    → %s / %s / %s  (conf=%.2f  geo=%q)\n",
				loc.City, loc.Kecamatan, loc.Kelurahan, loc.Confidence, loc.GeoQuery)
		}
		fmt.Println()

		time.Sleep(1500 * time.Millisecond)
	}
}
