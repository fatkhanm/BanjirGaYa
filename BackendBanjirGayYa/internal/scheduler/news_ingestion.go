// Package scheduler runs background jobs on a fixed schedule.
package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/banjirGaYa/backend/internal/news"
	"github.com/banjirGaYa/backend/internal/news/nlp"
	"github.com/banjirGaYa/backend/pkg/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// jakartaLoc is Asia/Jakarta (WIB, UTC+7). Falls back to UTC if the timezone
// database is unavailable (e.g. scratch Docker images).
var jakartaLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Println("[scheduler] Asia/Jakarta not found, falling back to UTC")
		return time.UTC
	}
	return loc
}()

// NewsIngestionScheduler runs the news ingestion pipeline once on startup then
// every day at midnight WIB (Asia/Jakarta).
type NewsIngestionScheduler struct {
	pipeline *news.Pipeline
	apiKey   string
}

// NewNewsIngestionScheduler wires up the scheduler using the provided pool and
// config. Returns nil (and logs a warning) if prerequisites are missing so the
// caller can skip Start safely.
func NewNewsIngestionScheduler(pool *pgxpool.Pool, cfg *config.Config) *NewsIngestionScheduler {
	if pool == nil {
		log.Println("[scheduler] no database pool — news ingestion scheduler disabled")
		return nil
	}
	if cfg.NewsAPIKey == "" {
		log.Println("[scheduler] NEWS_API_KEY not set — news ingestion scheduler disabled")
		return nil
	}

	pipelineCfg := news.DefaultPipelineConfig()
	extractor := nlp.NewRuleBasedExtractor()
	pipeline := news.NewPipeline(pool, cfg.NewsAPIKey, extractor, pipelineCfg)

	return &NewsIngestionScheduler{
		pipeline: pipeline,
		apiKey:   cfg.NewsAPIKey,
	}
}

// Start launches the scheduler in a background goroutine. The goroutine stops
// when ctx is cancelled (e.g. on SIGTERM).
func (s *NewsIngestionScheduler) Start(ctx context.Context) {
	if s == nil {
		return
	}
	go s.loop(ctx)
}

// loop runs the pipeline immediately, then waits until the next midnight WIB
// and repeats every 24 hours.
func (s *NewsIngestionScheduler) loop(ctx context.Context) {
	// Run once right away so the service starts with fresh data.
	s.runOnce(ctx)

	for {
		next := nextMidnight()
		wait := time.Until(next)
		log.Printf("[scheduler] next news ingestion at %s WIB (%s from now)",
			next.Format("2006-01-02 15:04:05"), wait.Round(time.Minute))

		select {
		case <-ctx.Done():
			log.Println("[scheduler] news ingestion scheduler stopped")
			return
		case <-time.After(wait):
			s.runOnce(ctx)
		}
	}
}

// runOnce executes the full pipeline and logs a summary.
func (s *NewsIngestionScheduler) runOnce(ctx context.Context) {
	log.Println("[scheduler] starting daily news ingestion...")
	start := time.Now()

	result, err := s.pipeline.Run(ctx)
	elapsed := time.Since(start)

	if err != nil {
		log.Printf("[scheduler] news ingestion error after %s: %v", elapsed.Round(time.Millisecond), err)
		return
	}

	log.Printf("[scheduler] news ingestion done in %s — fetched=%d scraped=%d events_added=%d skipped=%d errors=%d",
		elapsed.Round(time.Millisecond),
		result.ArticlesFetched,
		result.ArticlesScraped,
		result.FloodEventsAdded,
		result.ArticlesSkipped,
		len(result.Errors),
	)
}

// nextMidnight returns the start of tomorrow in Asia/Jakarta.
func nextMidnight() time.Time {
	now := time.Now().In(jakartaLoc)
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, jakartaLoc)
}
