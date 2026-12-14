-- +goose NO TRANSACTION
-- +goose Up
-- The platform admin's tenant list, by name.
CREATE INDEX CONCURRENTLY tenants_name_idx ON tenants (lower(name), id) WHERE deleted_at IS NULL;
-- The platform admin's user search, by part of the username or display name.
CREATE INDEX CONCURRENTLY users_search_trgm_idx ON users USING gin (username gin_trgm_ops, display_name gin_trgm_ops);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS users_search_trgm_idx;
DROP INDEX CONCURRENTLY IF EXISTS tenants_name_idx;
