CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Users
CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,
    name        VARCHAR(255) NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users (email);

-- Shortened URLs
CREATE TABLE urls (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    short_code   VARCHAR(10) UNIQUE NOT NULL,
    original_url TEXT NOT NULL,
    user_id      UUID REFERENCES users(id) ON DELETE SET NULL,
    click_count  INTEGER NOT NULL DEFAULT 0,
    expires_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_urls_short_code ON urls (short_code);
CREATE INDEX idx_urls_user_id ON urls (user_id);

-- Click analytics
CREATE TABLE clicks (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    url_id     UUID NOT NULL REFERENCES urls(id) ON DELETE CASCADE,
    referrer   TEXT,
    user_agent TEXT,
    ip_address VARCHAR(45) NOT NULL,
    country    VARCHAR(2),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_clicks_url_id ON clicks (url_id, created_at DESC);
