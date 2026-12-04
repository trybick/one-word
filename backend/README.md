# one-word backend

Go + Postgres API for email magic-link sign-in and per-user attempt history.
Standard library `net/http`, `pgx`, plain SQL migrations embedded in the binary
(`internal/storage/migrations`, applied on start and recorded in `schema_migrations`).

## Run it

Requires Go 1.26.11+ (the `go` directive pins a patched toolchain; `go` fetches it automatically) and Docker.

If a volume from the round-1 server is still around, startup fails with `relation "users" already exists`. Wipe it first: `docker compose down -v`.

```bash
cd backend
export POSTGRES_PASSWORD=$(openssl rand -hex 16)   # pick your own; nothing is defaulted
docker compose up -d

export DATABASE_URL="postgres://oneword:$POSTGRES_PASSWORD@localhost:5432/oneword?sslmode=disable"
export LINK_BASE_URL="https://example.com/signin"  # page that POSTs ?token= to /auth/verify
export EMAIL_MODE=dev                              # logs links to stdout; the only sender so far
go run .
```

The server refuses to start if `DATABASE_URL`, `LINK_BASE_URL` or `EMAIL_MODE` is missing or invalid.
`PORT` (default `8080`) and `TRUSTED_PROXY_CIDRS` (comma-separated CIDRs; empty means ignore `X-Forwarded-For`) are optional.

There is no app or web landing for the emailed link yet. That is follow-up work (deep link / web page that POSTs the token). Until then, copy the token from the dev log:

```bash
curl -X POST localhost:8080/auth/request-link -d '{"email":"you@example.com"}'
# server log: magic link for you@example.com: https://example.com/signin?token=<token>
curl -X POST localhost:8080/auth/verify -d '{"token":"<token>"}'      # -> session_token
curl localhost:8080/api/me -H "Authorization: Bearer <session_token>"
```

## API

| Endpoint | Auth | Notes |
| --- | --- | --- |
| `POST /auth/request-link` `{"email"}` | | Emails a single-use link valid for 15 minutes. Tagged addresses share per-mailbox minute and hourly (5) caps; a bare address is only limited against itself, so tags cannot spend its allowance. Each client IP may be issued 5 links per minute (IPv6 is masked to `/64`; `X-Forwarded-For` is read only from a trusted peer, every header value). `429` + `Retry-After` for the limit that applied. A new link marks earlier unused links for that address used. |
| `POST /auth/verify` `{"token"}` | | Redeems the link and returns `{"session_token","user"}`. Any bad link gives the same `400`. |
| `POST /auth/logout` | session | Deletes the session. |
| `GET /api/me` | session | |
| `POST /api/attempts` `{"word_hanzi","word_pinyin","score","passed"}` | session | `score` is required, 0 to 1, stored as `NUMERIC(4,3)`. |
| `GET /api/history?limit=100` | session | Newest first, max 1000. |

Sessions are `Authorization: Bearer <token>` (scheme is case-insensitive).

## Design notes

- **Opaque sessions, not JWT.** Every authenticated request already reads Postgres, so statelessness buys nothing,
  while a session row gives real logout, expiry (30 days), and removal when a user is deleted. There is no signing secret to manage.
- **Tokens are 32 random bytes, URL-safe, unpadded, and only their SHA-256 is stored** (magic links and sessions alike).
- **The emailed link is meant to open a client that POSTs the token to `/auth/verify`.** A GET that consumed the token
  would be burned by email link scanners. The client landing is not in this PR.
- Redeeming a link is one `UPDATE ... WHERE used_at IS NULL AND created_at > now() - 15 minutes RETURNING`,
  in the same transaction that upserts the user and creates the session.
- Issuance rows live for the hourly quota window, separately from 15-minute redemption tokens. Expired tokens, old issuances, and expired sessions are deleted every 10 minutes.

## Tests

`TEST_DATABASE_URL` is required for `./internal/api` (a throwaway database; tests truncate its tables). `go test ./...` fails if it is unset.

```bash
docker compose exec postgres createdb -U oneword oneword_test
export TEST_DATABASE_URL="postgres://oneword:$POSTGRES_PASSWORD@localhost:5432/oneword_test?sslmode=disable"
go vet ./... && go test ./... -race -count=1 -p 1
```

CI runs the same suite against `postgres:16`.

## Not built yet

- App/web page that opens the emailed link and POSTs the token (no CORS on the API until that exists).
- A cloud pronunciation scorer proxy, next to the handlers in `internal/api`, behind `requireSession`.
- Real email delivery: another `email.Sender` plus a new `EMAIL_MODE` case in `main.go`.
