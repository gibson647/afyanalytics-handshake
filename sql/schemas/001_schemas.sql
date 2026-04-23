-- +goose Up
CREATE TABLE handshake_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    handshake_token TEXT NOT NULL,
    platform_key TEXT NOT NULL,
    expires_at TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'initiated',
    access_token TEXT,
    refresh_token TEXT,
    auth_expires_at TEXT,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);


-- +goose Down
DROP TABLE IF EXISTS handshake_sessions;