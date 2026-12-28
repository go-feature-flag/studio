-- +goose Up
-- +goose StatementBegin
-- distribution_changed_at is when the flag last started serving something
-- different: a saved version whose payload differs from the one it replaced
-- outside metadata, trackEvents and version (fields that don't change who gets
-- which variation). Enabling or disabling a flag doesn't move it, unlike
-- updated_at. The home dashboard calls a flag stale once it has served one
-- variation to everyone for 30 days. The jsonb comparison ignores key order and
-- formatting, and must match repository.FlagRepo.UpdateCurrentVersion.
ALTER TABLE flags ADD COLUMN distribution_changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

-- Existing flags: the creation time of the last version that changed the
-- served payload (the latest version is the current one, as every save writes
-- both); a flag without versions keeps its creation time.
UPDATE flags f SET distribution_changed_at = COALESCE((
    SELECT MAX(v.created_at)
    FROM (SELECT created_at,
                 payload::jsonb - '{metadata,trackEvents,version}'::text[] AS serving,
                 LAG(payload::jsonb - '{metadata,trackEvents,version}'::text[])
                     OVER (ORDER BY version_number) AS previous
          FROM flag_versions WHERE flag_id = f.id) v
    WHERE v.previous IS DISTINCT FROM v.serving
), f.created_at);
-- +goose StatementEnd

-- +goose Down
ALTER TABLE flags DROP COLUMN distribution_changed_at;
