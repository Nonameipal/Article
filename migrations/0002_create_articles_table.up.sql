CREATE TABLE IF NOT EXISTS articles (
    id SERIAL PRIMARY KEY,
    created_by VARCHAR(255) NOT NULL,
    updated_by VARCHAR(255),
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    cover_url VARCHAR(255) DEFAULT '',
    text TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'published',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ,
    CONSTRAINT articles_created_by_not_empty CHECK (length(btrim(created_by)) > 0),
    CONSTRAINT articles_title_not_empty CHECK (length(btrim(title)) > 0),
    CONSTRAINT articles_description_not_empty CHECK (length(btrim(description)) > 0),
    CONSTRAINT articles_text_not_empty CHECK (length(btrim(text)) > 0),
    CONSTRAINT articles_status_check CHECK (status IN ('published', 'edited', 'deleted'))
);

CREATE INDEX IF NOT EXISTS idx_articles_created_by ON articles(created_by);
CREATE INDEX IF NOT EXISTS idx_articles_created_at ON articles(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_articles_status ON articles(status);
