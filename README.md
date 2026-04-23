# Afya Handshake Service

Small Go service for completing the Afyanalytics external platform handshake flow.

## Required Environment Variables

- `AFYA_BASE_URL`
- `PLATFORM_NAME`
- `PLATFORM_KEY`
- `PLATFORM_SECRET`
- `CALLBACK_URL`

Optional:

- `PORT` default: `8080`
- `DB_PATH` default: `./data/afya.db`

## Run Migrations

Migrations are managed manually with `goose` from the terminal.

```bash
goose -dir sql/schemas sqlite3 ./data/afya.db up
```

## Local Endpoints

### `POST /handshake/initiate`

Starts the upstream handshake using configured platform credentials.

Example response includes:

- handshake expiry time
- upstream message
- handshake token from Afyanalytics

### `POST /handshake/complete`

Completes a stored handshake using the token you previously retrieved.

Request body:

```json
{
  "handshake_token": "xyz789abc..."
}
```

### `GET /handshake/latest`

Returns a safe summary of the latest handshake record without exposing stored tokens.

## Flow

1. Call `/handshake/initiate`.
2. Store the returned `handshake_token`.
3. Call `/handshake/complete` with that token before it expires.
4. If the handshake token is expired, initiate a new handshake and try again.

## Token Handling

- Handshake tokens are stored in plain text so the service can look them up for completion.
- Access tokens and refresh tokens are bcrypt-hashed before being saved.
- Logs include expiry and success/failure information, but do not include token values.
