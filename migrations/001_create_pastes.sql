CREATE TABLE IF NOT EXISTS pastes (
    id              VARCHAR(16) PRIMARY KEY,
    content         TEXT NOT NULL,
    language        VARCHAR(32),
    expires_at      TIMESTAMPTZ,
    burn_after_read BOOLEAN DEFAULT FALSE,
    view_count      INT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pastes_expires_at ON pastes(expires_at) WHERE expires_at IS NOT NULL;