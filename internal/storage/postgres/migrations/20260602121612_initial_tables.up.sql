CREATE TABLE pastes (
    id UUID PRIMARY KEY DEFAULT uuidv7(), -- requires PostgreSQL 18
    slug TEXT NOT NULL UNIQUE,
    title TEXT,
    content_hash TEXT NOT NULL,
    content_size BIGINT NOT NULL,
    tags TEXT[] DEFAULT '{}',
    category TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ
);

CREATE INDEX idx_pastes_slug ON pastes (slug);
CREATE INDEX idx_pastes_expires_at ON pastes (expires_at)
    WHERE expires_at IS NOT NULL;
