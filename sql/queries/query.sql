-- name: CreateHandshakeSession :exec
INSERT INTO handshake_sessions (
  handshake_token,
  platform_key,
  expires_at,
  status
) VALUES (?, ?, ?, ?);

-- name: GetLatestHandshakeSession :one
SELECT
  id,
  handshake_token,
  platform_key,
  expires_at,
  status,
  access_token,
  refresh_token,
  auth_expires_at,
  created_at,
  updated_at
FROM handshake_sessions
ORDER BY id DESC
LIMIT 1;

-- name: GetHandshakeSessionByToken :one
SELECT
  id,
  handshake_token,
  platform_key,
  expires_at,
  status,
  access_token,
  refresh_token,
  auth_expires_at,
  created_at,
  updated_at
FROM handshake_sessions
WHERE handshake_token = ?
LIMIT 1;

-- name: CompleteHandshakeSession :exec
UPDATE handshake_sessions
SET
  status = ?,
  access_token = ?,
  refresh_token = ?,
  auth_expires_at = ?,
  updated_at = CURRENT_TIMESTAMP
WHERE handshake_token = ?;

-- name: MarkHandshakeSessionStatus :exec
UPDATE handshake_sessions
SET
  status = ?,
  updated_at = CURRENT_TIMESTAMP
WHERE handshake_token = ?;