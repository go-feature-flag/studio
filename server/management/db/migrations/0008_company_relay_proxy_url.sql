-- +goose Up
-- Where the company's relay proxy is reachable from applications, shown in the
-- code samples; '' keeps their <your-relay-proxy-url> placeholder.
ALTER TABLE companies ADD COLUMN relay_proxy_url TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE companies DROP COLUMN relay_proxy_url;
