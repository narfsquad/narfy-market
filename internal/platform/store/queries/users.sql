-- name: GetUserByDiscordID :one
SELECT * FROM users WHERE discord_id = ?;

-- name: CreateUser :one
INSERT INTO users (discord_id, username, display_name, avatar_url, is_admin)
VALUES (@discord_id, @username, @display_name, @avatar_url, @is_admin)
RETURNING *;

-- name: UpdateUserProfile :one
-- Refreshes the Discord profile. The admin flag is sticky: once granted it is
-- never revoked by a login.
UPDATE users
SET username     = @username,
    display_name = @display_name,
    avatar_url   = @avatar_url,
    is_admin     = is_admin OR @is_admin,
    updated_at   = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: CreditUser :one
UPDATE users
SET balance = balance + @amount, updated_at = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id
RETURNING balance;

-- name: DebitUser :one
-- Returns no row when the user cannot afford the debit.
UPDATE users
SET balance = balance - @amount, updated_at = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id AND balance >= @amount
RETURNING balance;

-- name: Leaderboard :many
-- Only what users paid themselves counts, not the free stake of the house.
SELECT u.id,
       u.display_name,
       u.avatar_url,
       u.balance,
       CAST(coalesce(sum(CASE WHEN m.status = 'open' THEN p.stake - p.free_stake END), 0) AS INTEGER) AS at_stake
FROM users u
LEFT JOIN positions p ON p.user_id = u.id
LEFT JOIN markets m ON m.id = p.market_id
GROUP BY u.id
ORDER BY u.balance + coalesce(sum(CASE WHEN m.status = 'open' THEN p.stake - p.free_stake END), 0) DESC, u.id
LIMIT @row_limit;
