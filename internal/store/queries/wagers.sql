-- name: GetWagerByIdempotencyKey :one
SELECT * FROM wagers WHERE user_id = ? AND idempotency_key = ?;

-- name: CreateWager :one
INSERT INTO wagers (market_id, user_id, side, guess, amount, idempotency_key)
VALUES (@market_id, @user_id, @side, @guess, @amount, @idempotency_key)
RETURNING *;

-- name: AddToPosition :one
-- Adds stake to a position. For numeric markets the guess is locked in with
-- the first wager: a top-up with a different guess returns no row.
INSERT INTO positions (market_id, user_id, side, guess, stake)
VALUES (@market_id, @user_id, @side, @guess, @stake)
ON CONFLICT (market_id, user_id, outcome) DO UPDATE
SET stake      = positions.stake + excluded.stake,
    updated_at = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE positions.guess IS excluded.guess
RETURNING *;

-- name: ListMarketPositions :many
SELECT sqlc.embed(p), u.display_name, u.avatar_url
FROM positions p
JOIN users u ON u.id = p.user_id
WHERE p.market_id = ?
ORDER BY p.stake DESC, p.user_id;

-- name: ListUserPositions :many
SELECT sqlc.embed(p), m.title, m.kind, m.status, m.closes_at, m.unit, m.resolved_outcome, m.resolved_value
FROM positions p
JOIN markets m ON m.id = p.market_id
WHERE p.user_id = ?
ORDER BY m.status, m.closes_at, p.market_id;

-- name: SetPositionPayout :exec
UPDATE positions
SET payout = @payout, updated_at = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE market_id = @market_id AND user_id = @user_id AND outcome = @outcome;

-- name: ListRecentWagers :many
SELECT w.id, w.side, w.guess, w.amount, w.created_at, u.id AS user_id, u.display_name, u.avatar_url
FROM wagers w
JOIN users u ON u.id = w.user_id
WHERE w.market_id = @market_id
ORDER BY w.created_at DESC, w.id DESC
LIMIT @row_limit;
