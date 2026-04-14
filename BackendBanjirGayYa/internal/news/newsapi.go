package news

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const newsAPIBaseURL = "https://newsapi.org/v2/everything"

// NewsAPIClient fetches flood-related article metadata from NewsAPI.org.
type NewsAPIClient struct {
	apiKey string
	client *http.Client
}

// NewsAPIArticle is one result from the NewsAPI response.
type NewsAPIArticle struct {
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Source      string    // populated from response.source.name
	PublishedAt time.Time `json:"publishedAt"`
	Description string    `json:"description"`
}

type newsAPISource struct {
	Name string `json:"name"`
}

type newsAPIRawArticle struct {
	Title       string        `json:"title"`
	URL         string        `json:"url"`
	Source      newsAPISource `json:"source"`
	PublishedAt time.Time     `json:"publishedAt"`
	Description string        `json:"description"`
}

type newsAPIResponse struct {
	Status       string              `json:"status"`
	TotalResults int                 `json:"totalResults"`
	Articles     []newsAPIRawArticle `json:"articles"`
	Message      string              `json:"message"` // populated on error
}

// NewNewsAPIClient creates a client with the given API key.
func NewNewsAPIClient(apiKey string) *NewsAPIClient {
	return &NewsAPIClient{
		apiKey: apiKey,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

// FetchFloodArticles returns articles about Jabodetabek flooding from the last
// `days` days. Uses Indonesian flood keywords and limits results to kompas.com
// and inews.id.
//
// NewsAPI free tier: 100 requests/day, max 100 articles per request.
func (c *NewsAPIClient) FetchFloodArticles(days int) ([]NewsAPIArticle, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("NEWS_API_KEY is not set")
	}

	from := time.Now().UTC().AddDate(0, 0, -days).Format("2006-01-02")

	params := url.Values{}
	// Indonesian flood terms for Jabodetabek
	params.Set("q", `(banjir OR genangan OR terendam OR "banjir kiriman") AND (jakarta OR bogor OR depok OR tangerang OR bekasi)`)
	params.Set("language", "id")
	params.Set("domains", "kompas.com,inews.id")
	params.Set("from", from)
	params.Set("sortBy", "publishedAt")
	params.Set("pageSize", "100")
	params.Set("apiKey", c.apiKey)

	reqURL := newsAPIBaseURL + "?" + params.Encode()

	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("User-Agent", "BanjirGaYa/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("newsapi request: %w", err)
	}
	defer resp.Body.Close()

	var result newsAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding newsapi response: %w", err)
	}

	if result.Status != "ok" {
		return nil, fmt.Errorf("newsapi error: %s", result.Message)
	}

	articles := make([]NewsAPIArticle, 0, len(result.Articles))
	for _, a := range result.Articles {
		if a.URL == "" || a.Title == "[Removed]" {
			continue
		}
		articles = append(articles, NewsAPIArticle{
			Title:       a.Title,
			URL:         a.URL,
			Source:      a.Source.Name,
			PublishedAt: a.PublishedAt,
			Description: a.Description,
		})
	}
	return articles, nil
}
