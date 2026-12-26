-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
token,
created_at,
updated_at,
user_id,
expires_at
)
VALUES (
$1,
NOW(),
NOW(),
$2,
$3
)
RETURNING *;



-- name: GetUserFromRefreshToken :one
SELECT user_id from refresh_tokens where expires_at > CURRENT_TIMESTAMP AND token = $1 AND revoked_at IS NULL;


-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
set 
revoked_at = CURRENT_TIMESTAMP,
updated_at = CURRENT_TIMESTAMP
WHERE token = $1;