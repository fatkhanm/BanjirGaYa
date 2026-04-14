package news

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// ScrapedArticle is the full-text content extracted from a news article URL.
type ScrapedArticle struct {
	URL     string
	Title   string
	Content string // joined article paragraphs
	Source  string // "kompas" | "inews" | "unknown"
}

// Scraper fetches and parses article content from supported Indonesian news sites.
type Scraper struct {
	client *http.Client
}

// NewScraper creates a scraper with a sensible timeout.
func NewScraper() *Scraper {
	return &Scraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

// Scrape fetches article content from the given URL.
// Returns a partial result (title + description) on scraping error so the
// pipeline can still attempt NLP extraction from the NewsAPI metadata.
func (s *Scraper) Scrape(articleURL string) (ScrapedArticle, error) {
	parsed, err := url.Parse(articleURL)
	if err != nil {
		return ScrapedArticle{}, fmt.Errorf("invalid url: %w", err)
	}

	source := detectSource(parsed.Host)

	req, err := http.NewRequest(http.MethodGet, articleURL, nil)
	if err != nil {
		return ScrapedArticle{}, fmt.Errorf("building request: %w", err)
	}
	// Mimic a real browser to avoid simple bot blocks
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36")
	req.Header.Set("Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := s.client.Do(req)
	if err != nil {
		return ScrapedArticle{Source: source, URL: articleURL}, fmt.Errorf("http get %s: %w", articleURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ScrapedArticle{Source: source, URL: articleURL},
			fmt.Errorf("status %d for %s", resp.StatusCode, articleURL)
	}

	// Limit body read to 2 MB to avoid huge pages
	body := io.LimitReader(resp.Body, 2<<20)

	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return ScrapedArticle{Source: source, URL: articleURL}, fmt.Errorf("parsing html: %w", err)
	}

	title, content := extractBySource(doc, source)

	return ScrapedArticle{
		URL:     articleURL,
		Title:   title,
		Content: content,
		Source:  source,
	}, nil
}

// ---------------------------------------------------------------------------
// Source-specific selectors
// ---------------------------------------------------------------------------

// selectorSet defines the CSS selectors to try for a given news site.
// Multiple selectors are tried in order; the first non-empty result wins.
type selectorSet struct {
	title   []string
	content []string
}

var selectorsBySource = map[string]selectorSet{
	"kompas": {
		title: []string{
			"h1.read__title",
			"h1[class*='read__title']",
			"h1",
		},
		content: []string{
			"div.read__content",
			"div[class*='read__content']",
			"article",
		},
	},
	"inews": {
		title: []string{
			"h1.detail-judul",
			"h1.article-title",
			"h1",
		},
		content: []string{
			"div.detail-desc",
			"div.detail-content",
			"div[class*='article-body']",
			"div[class*='detail-']",
			"article",
		},
	},
}

var fallbackSelectors = selectorSet{
	title:   []string{"h1"},
	content: []string{"article", "main", "div[class*='content']", "div[class*='article']"},
}

func extractBySource(doc *goquery.Document, source string) (title, content string) {
	selectors, ok := selectorsBySource[source]
	if !ok {
		selectors = fallbackSelectors
	}

	// Extract title
	for _, sel := range selectors.title {
		t := strings.TrimSpace(doc.Find(sel).First().Text())
		if t != "" {
			title = t
			break
		}
	}

	// Extract content paragraphs
	var paragraphs []string
	for _, sel := range selectors.content {
		container := doc.Find(sel).First()
		if container.Length() == 0 {
			continue
		}
		container.Find("p").Each(func(_ int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			if len(text) > 30 { // skip navigation / button text
				paragraphs = append(paragraphs, text)
			}
		})
		if len(paragraphs) > 0 {
			break
		}
	}

	content = strings.Join(paragraphs, " ")
	return title, content
}

// detectSource maps a hostname to a short source identifier.
func detectSource(host string) string {
	host = strings.ToLower(host)
	switch {
	case strings.Contains(host, "kompas"):
		return "kompas"
	case strings.Contains(host, "inews"):
		return "inews"
	default:
		return "unknown"
	}
}
