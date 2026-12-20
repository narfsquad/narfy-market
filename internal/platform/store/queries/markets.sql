-- name: CreateMarket :one
INSERT INTO markets (kind, title, description, unit, tolerance, tags, closes_at, created_by)
VALUES (@kind, @title, @description, @unit, @tolerance, @tags, @closes_at, @created_by)
RETURNING *;

-- name: GetMarket :one
SELECT * FROM markets WHERE id = ?;

-- name: ListMarketsWithStats :many
SELECT sqlc.embed(m),
       u.display_name AS creator_name,
       u.avatar_url   AS creator_avatar_url,
       CAST(coalesce(sum(p.stake), 0) AS INTEGER)                                AS total_pool,
       CAST(coalesce(sum(CASE WHEN p.side = 'yes' THEN p.stake END), 0) AS INTEGER) AS yes_pool,
       CAST(count(DISTINCT p.user_id) AS INTEGER)                                AS participants,
       CAST(coalesce(sum(CASE WHEN p.user_id = @viewer_id THEN p.stake END), 0) AS INTEGER) AS viewer_stake
FROM markets m
LEFT JOIN users u ON u.id = m.created_by
LEFT JOIN positions p ON p.market_id = m.id
WHERE m.status = coalesce(CAST(sqlc.narg(status) AS TEXT), m.status)
GROUP BY m.id
ORDER BY m.closes_at, m.id;

-- name: GetMarketWithStats :one
SELECT sqlc.embed(m),
       u.display_name AS creator_name,
       u.avatar_url   AS creator_avatar_url,
       CAST(coalesce(sum(p.stake), 0) AS INTEGER)                                AS total_pool,
       CAST(coalesce(sum(CASE WHEN p.side = 'yes' THEN p.stake END), 0) AS INTEGER) AS yes_pool,
       CAST(count(DISTINCT p.user_id) AS INTEGER)                                AS participants,
       CAST(coalesce(sum(CASE WHEN p.user_id = @viewer_id THEN p.stake END), 0) AS INTEGER) AS viewer_stake
FROM markets m
LEFT JOIN users u ON u.id = m.created_by
LEFT JOIN positions p ON p.market_id = m.id
WHERE m.id = @id
GROUP BY m.id;

-- name: UpdateMarket :one
UPDATE markets
SET title       = coalesce(sqlc.narg(title), title),
    description = coalesce(sqlc.narg(description), description),
    unit        = coalesce(sqlc.narg(unit), unit),
    tolerance   = CASE WHEN kind = 'numeric' THEN coalesce(sqlc.narg(tolerance), tolerance) END,
    tags        = coalesce(sqlc.narg(tags), tags),
    closes_at   = coalesce(sqlc.narg(closes_at), closes_at),
    updated_at  = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id AND status = 'open'
RETURNING *;

-- name: ResolveMarket :one
UPDATE markets
SET status             = 'resolved',
    resolved_outcome   = @resolved_outcome,
    resolved_value     = @resolved_value,
    resolved_option_id = @resolved_option_id,
    resolution_note  = @resolution_note,
    resolved_at      = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now'),
    updated_at       = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id AND status = 'open'
RETURNING *;

-- name: CancelMarket :one
UPDATE markets
SET status          = 'cancelled',
    resolution_note = @resolution_note,
    resolved_at     = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now'),
    updated_at      = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id AND status = 'open'
RETURNING *;

-- name: MarketHistory :many
-- Running pool sizes after every wager, used to draw the odds chart. Choice
-- markets accumulate option_id / amount per option in Go.
SELECT w.created_at,
       w.option_id,
       w.amount,
       CAST(sum(CASE WHEN w.side = 'yes' THEN w.amount ELSE 0 END) OVER running AS INTEGER) AS yes_pool,
       CAST(sum(w.amount) OVER running AS INTEGER)                                         AS total_pool
FROM wagers w
WHERE w.market_id = ?
WINDOW running AS (ORDER BY w.created_at, w.id)
ORDER BY w.created_at, w.id;

-- name: CreateMarketOption :one
INSERT INTO market_options (market_id, position, label)
VALUES (@market_id, @position, @label)
RETURNING *;

-- name: GetMarketOption :one
SELECT * FROM market_options WHERE id = ?;

-- name: ListOptionPools :many
-- Options with their pool, for one market or (market_id NULL) all markets.
SELECT sqlc.embed(o),
       CAST(coalesce(sum(p.stake), 0) AS INTEGER) AS pool
FROM market_options o
LEFT JOIN positions p ON p.option_id = o.id
WHERE o.market_id = coalesce(sqlc.narg(market_id), o.market_id)
GROUP BY o.id
ORDER BY o.market_id, o.position;
