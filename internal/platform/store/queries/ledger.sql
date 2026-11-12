-- name: CreateLedgerEntry :exec
INSERT INTO ledger_entries (user_id, market_id, wager_id, delta, reason, balance_after)
VALUES (@user_id, @market_id, @wager_id, @delta, @reason, @balance_after);

-- name: ListUserLedger :many
SELECT sqlc.embed(l), m.title AS market_title
FROM ledger_entries l
LEFT JOIN markets m ON m.id = l.market_id
WHERE l.user_id = @user_id
ORDER BY l.created_at DESC, l.id DESC
LIMIT @row_limit;
