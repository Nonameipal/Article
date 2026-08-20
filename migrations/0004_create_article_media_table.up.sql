-- Active: 1752440061054@@127.0.0.1@5432@article
CREATE TABLE IF NOT EXISTS article_media (
    id SERIAL PRIMARY KEY,
    article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    type VARCHAR(10) NOT NULL,
    url TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT article_media_type_check CHECK (type IN ('image', 'video')),
    CONSTRAINT article_media_url_not_empty CHECK (length(btrim(url)) > 0),
    CONSTRAINT article_media_sort_order_check CHECK (sort_order > 0)
);

CREATE INDEX IF NOT EXISTS idx_article_media_article_id ON article_media(article_id);
