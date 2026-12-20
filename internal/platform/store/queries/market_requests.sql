-- name: CreateMarketRequest :one
INSERT INTO market_requests (requested_by, kind, title, description, options, unit, tolerance, tags, closes_at)
VALUES (@requested_by, @kind, @title, @description, @options, @unit, @tolerance, @tags, @closes_at)
RETURNING *;

-- name: GetMarketRequest :one
SELECT * FROM market_requests WHERE id = ?;

-- name: ListMarketRequests :many
SELECT sqlc.embed(r), u.display_name AS requester_name
FROM market_requests r
JOIN users u ON u.id = r.requested_by
WHERE r.status = coalesce(CAST(sqlc.narg(status) AS TEXT), r.status)
ORDER BY r.created_at DESC, r.id DESC;

-- name: ListUserMarketRequests :many
SELECT sqlc.embed(r), u.display_name AS requester_name
FROM market_requests r
JOIN users u ON u.id = r.requested_by
WHERE r.requested_by = ?
ORDER BY r.created_at DESC, r.id DESC;

-- name: UpdateMarketRequest :one
UPDATE market_requests
SET kind        = coalesce(CAST(sqlc.narg(kind) AS TEXT), kind),
    title       = coalesce(sqlc.narg(title), title),
    description = coalesce(sqlc.narg(description), description),
    options     = coalesce(sqlc.narg(options), options),
    unit        = coalesce(sqlc.narg(unit), unit),
    tolerance   = coalesce(sqlc.narg(tolerance), tolerance),
    tags        = coalesce(sqlc.narg(tags), tags),
    closes_at   = coalesce(sqlc.narg(closes_at), closes_at),
    updated_at  = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id AND status = 'pending'
RETURNING *;

-- name: ReviewMarketRequest :one
UPDATE market_requests
SET status      = @status,
    review_note = @review_note,
    reviewed_by = @reviewed_by,
    market_id   = @market_id,
    reviewed_at = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now'),
    updated_at  = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id AND status = 'pending'
RETURNING *;
