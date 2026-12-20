-- +goose Up
-- Free form labels to group and filter markets, as a JSON array of strings.
-- Suggestions carry them over to the market on approval.
ALTER TABLE markets ADD COLUMN tags TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(tags));
ALTER TABLE market_requests ADD COLUMN tags TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(tags));

-- +goose Down
ALTER TABLE market_requests DROP COLUMN tags;
ALTER TABLE markets DROP COLUMN tags;
