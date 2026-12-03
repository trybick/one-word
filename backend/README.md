# One-Word Backend

Go backend for the one-word Mandarin pronunciation app, providing email magic-link authentication and user history sync.

## Architecture

- **Auth**: Magic link email authentication with JWT sessions
- **Storage**: PostgreSQL via pgx with plain SQL
- **Email**: Interface-based design with dev implementation (logs links to stdout)

Sessions use JWT (stateless, no DB storage needed) rather than opaque tokens because:
- Simpler implementation for this use case
- No session table or cleanup needed
- Logout handled client-side by discarding the token
- Sufficient security with proper expiration and secret management

## Running Locally

### Prerequisites

- Go 1.22+
- Docker & Docker Compose

### Start the database

Using Docker Compose:
```bash
cd backend
docker-compose up -d
```

Or install and start PostgreSQL directly:
```bash
# Ubuntu/Debian
sudo apt-get install postgresql postgresql-contrib
sudo service postgresql start

# Create database and user
sudo -u postgres psql -c "CREATE DATABASE oneword;"
sudo -u postgres psql -c "CREATE USER oneword WITH PASSWORD 'oneword_dev';"
sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE oneword TO oneword;"
sudo -u postgres psql -d oneword -c "GRANT ALL ON SCHEMA public TO oneword;"
```

### Run the server

```bash
go run main.go
```

The server starts on `http://localhost:8080`.

### Environment Variables

- `DATABASE_URL`: PostgreSQL connection string (default: `postgres://oneword:oneword_dev@localhost:5432/oneword?sslmode=disable`)
- `JWT_SECRET`: Secret key for signing JWTs (default: `dev-secret-change-in-production`)
- `PORT`: HTTP port (default: `8080`)

## API Endpoints

### Auth

**POST /auth/request-link**
```json
{
  "email": "user@example.com"
}
```
Response: Magic link logged to console in dev mode.

**POST /auth/verify**
```json
{
  "token": "<magic-token>"
}
```
Response:
```json
{
  "session_token": "<jwt>",
  "user": {
    "id": "<uuid>",
    "email": "user@example.com"
  }
}
```

### Protected Endpoints (require `Authorization: Bearer <jwt>`)

**GET /api/me**

Returns current user info.

**POST /api/attempts**
```json
{
  "word_hanzi": "你好",
  "word_pinyin": "nǐ hǎo",
  "score": 0.95,
  "passed": true
}
```

**GET /api/history?limit=100**

Returns user's attempt history (most recent first).

**POST /api/score-pronunciation** (placeholder)

Future endpoint for proxying pronunciation scoring to cloud API.

## Testing

Run auth token tests:
```bash
go test ./internal/auth/...
```

## Development

The dev email sender logs magic links to stdout instead of sending real emails:
```
📧 Magic link for user@example.com:
   http://localhost:8080/auth/verify?token=abc123...
```
