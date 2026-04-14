CREATE TABLE news_articles (
    id                  BIGSERIAL PRIMARY KEY,
    url                 TEXT UNIQUE NOT NULL,
    title               TEXT NOT NULL,
    source              VARCHAR(50) NOT NULL,        -- 'kompas', 'inews', 'newsapi'
    published_at        TIMESTAMPTZ,
    scraped_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    content             TEXT,
    processed           BOOLEAN NOT NULL DEFAULT FALSE,
    flood_events_count  INT NOT NULL DEFAULT 0,
    extracted_locations JSONB                        -- raw NLP output for inspection
);

CREATE INDEX idx_news_articles_scraped_at   ON news_articles (scraped_at);
CREATE INDEX idx_news_articles_processed    ON news_articles (processed);
CREATE INDEX idx_news_articles_published_at ON news_articles (published_at);
