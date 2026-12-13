-- +goose Up
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
-- lets one GIN index hold tenant_id together with the name trigrams
CREATE EXTENSION IF NOT EXISTS btree_gin;

-- +goose Down
-- nothing to drop: extensions stay
