-- +goose Up
-- Token buckets of the API rate limits, shared by every replica so a limit
-- holds for the deployment, not per process. UNLOGGED: no WAL per request; a
-- crash or a failover empties the table, which only refills every bucket.
-- Rows idle for a minute are deleted (their bucket is full again by then).
CREATE UNLOGGED TABLE rate_limits (
    key        TEXT PRIMARY KEY,
    tokens     DOUBLE PRECISION NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
DROP TABLE rate_limits;
