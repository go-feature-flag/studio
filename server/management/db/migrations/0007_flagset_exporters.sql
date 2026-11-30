-- +goose Up
-- Exporters the relay proxy sends the flagset's evaluation and tracking events
-- to. Like notifiers they can hold secrets (webhook secret, storage account
-- key, cloud credentials), so they live apart from the flagset fields every
-- viewer reads.
ALTER TABLE flagsets ADD COLUMN exporters JSONB NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE flagsets DROP COLUMN exporters;
