-- +goose Up
-- The house adds a free stake to the first wager of every user in a market.
-- It is part of amount / stake, so pools and odds need no special handling.
-- These columns record how much of it was not paid by the user, because that
-- part is never refunded and does not count towards their net worth.
ALTER TABLE wagers ADD COLUMN free_amount INTEGER NOT NULL DEFAULT 0 CHECK (free_amount BETWEEN 0 AND amount);
ALTER TABLE positions ADD COLUMN free_stake INTEGER NOT NULL DEFAULT 0 CHECK (free_stake BETWEEN 0 AND stake);

-- +goose Down
ALTER TABLE positions DROP COLUMN free_stake;
ALTER TABLE wagers DROP COLUMN free_amount;
