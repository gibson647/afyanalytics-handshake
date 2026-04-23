# Afya Handshake Service

Small Go service for completing the Afyanalytics external platform handshake flow.

The service uses SQLite for local storage of handshake sessions and token metadata.

## Required Environment Variables

- `AFYA_BASE_URL`
- `PLATFORM_NAME`
- `PLATFORM_KEY`
- `PLATFORM_SECRET`
- `CALLBACK_URL`

Optional:

- `PORT` default: `8080`
- `DATABASE_URL` default: `./data/afya.db`

## Setup

1. Create and fill in a `.env` file with the required variables.
2. Run the database migrations.
3. Start the server from the project root.

```bash
go run ./cmd/server
```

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

Completes a stored handshake using the token you previously retrieved. If that handshake token is already expired, the service initiates a replacement handshake internally and completes using the fresh token.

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
4. If the supplied handshake token is expired, the service marks it as expired, initiates a new handshake internally, and completes the flow with the replacement token.

## Token Handling

- Handshake tokens are stored in plain text so the service can look them up for completion.
- Access tokens and refresh tokens are stored as returned by the upstream service.
- Logs include the handshake token, expiry, and success/failure information.
