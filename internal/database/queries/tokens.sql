-- name: CreateToken :one
INSERT INTO personal_access_tokens (user_id, name, token, abilities, expires_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetTokenByHash :one
SELECT * FROM personal_access_tokens 
WHERE token = $1 
AND (expires_at IS NULL OR expires_at > NOW())
LIMIT 1;

-- name: GetTokenByID :one
SELECT * FROM personal_access_tokens WHERE id = $1 LIMIT 1;

-- name: GetTokensByUserID :many
SELECT * FROM personal_access_tokens 
WHERE user_id = $1 
ORDER BY created_at DESC;

-- name: UpdateTokenLastUsed :exec
UPDATE personal_access_tokens
SET last_used_at = NOW(), updated_at = NOW()
WHERE id = $1;

-- name: UpdateTokenHash :one
UPDATE personal_access_tokens
SET token = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteToken :exec
DELETE FROM personal_access_tokens WHERE id = $1;

-- name: DeleteTokenByHash :exec
DELETE FROM personal_access_tokens WHERE token = $1;

-- name: DeleteAllUserTokens :exec
DELETE FROM personal_access_tokens WHERE user_id = $1;

-- name: DeleteExpiredTokens :exec
DELETE FROM personal_access_tokens WHERE expires_at < NOW();

-- name: CountUserTokens :one
SELECT COUNT(*) FROM personal_access_tokens WHERE user_id = $1;

-- name: GetTokenWithUser :one
SELECT 
    pat.*,
    u.id AS user_id,
    u.name AS user_name,
    u.email AS user_email,
    u.password AS user_password,
    u.email_verified_at AS user_email_verified_at,
    u.created_at AS user_created_at,
    u.updated_at AS user_updated_at
FROM personal_access_tokens pat
JOIN users u ON pat.user_id = u.id
WHERE pat.token = $1 
AND (pat.expires_at IS NULL OR pat.expires_at > NOW())
LIMIT 1;
