# Chirpy

A small Twitter-like HTTP API written in Go, built while following the
[Boot.dev](https://www.boot.dev) backend course.

Chirpy lets users register, log in, post short "chirps", browse and delete them,
and supports a paid tier (`is_chirpy_red`) that is granted by a webhook from an
external payments provider (Polka).

---

## Features

- **Users** — register, log in, update email/password
- **Auth** — Argon2id password hashing, JWT access tokens, revocable refresh tokens
- **Chirps** — create / list / get / delete, 140-character limit, profanity filter
- **Filtering** — `GET /api/chirps?author_id=<uuid>`
- **Webhooks** — Polka `user.upgraded` event flips `is_chirpy_red` to `true`
- **Admin** — request metrics page, dev-only database reset

---

## Prerequisites

| Requirement | Version | Notes |
|---|---|---|
| **Go** | 1.22+ | Uses `ServeMux` method/wildcard patterns |
| **PostgreSQL** | 13+ | Needs `gen_random_uuid()` |
| **goose** | v3 | Running migrations |
| **sqlc** | v1.27+ | Only if you change `.sql` files |

```bash
go version
psql --version
goose --version
sqlc version
```

---

## Quick start

```bash
# 1. clone
git clone https://github.com/joe-zzh/chirpy.git
cd chirpy

# 2. database
createdb chirpy

# 3. environment (see below)
cp .env.example .env   # then edit
goose up

# 4. generate DB code
sqlc generate

# 5. run
go run .
```

The server listens on **http://localhost:8080**.

---

## Environment variables

`.env` is loaded with [`godotenv`](https://github.com/joho/godotenv) at startup.

| Variable | Required | Description |
|---|---|---|
| `DB_URL` | ✅ | PostgreSQL connection string. **`?sslmode=disable` is required locally** — `lib/pq` defaults to requiring SSL |
| `JWT_SECRET` | ✅ | Secret used to sign/verify access tokens. Must be **≥ 32 bytes** |
| `POLKA_KEY` | ✅ | API key the Polka webhook must send |
| `PLATFORM` | ✅ | `dev` enables `POST /admin/reset`; anything else returns 403 |
| `GOOSE_DRIVER` / `GOOSE_DBSTRING` / `GOOSE_MIGRATION_DIR` | — | Let `goose` run with no arguments |

Sample `.env`:

```bash
DB_URL=postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable
JWT_SECRET=$(openssl rand -base64 64)
POLKA_KEY=some-shared-secret
PLATFORM=dev

GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable
GOOSE_MIGRATION_DIR=sql/schema
```

> ⚠️ **Never commit `.env`.** It contains the JWT signing key — leaking it lets
> anyone forge tokens for any user.

Generate a strong secret:

```bash
openssl rand -base64 64
```

---

## API

Base URL: `http://localhost:8080`

### Authentication model

```
login  →  access token (JWT, 1 hour)  +  refresh token (random, 60 days)
```

- **Access token** — send as `Authorization: Bearer <jwt>` on every protected endpoint.
- **Refresh token** — send as `Authorization: Bearer <refresh-token>` to `/api/refresh`
  and `/api/revoke` **only**.
- Access tokens are **stateless** (verified by signature, no DB lookup).
- Refresh tokens live in the `refresh_tokens` table, so they **can be revoked**.

### Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| `GET` | `/api/healthz` | — | Readiness probe, returns `200 OK` |
| `POST` | `/api/users` | — | Register `{email, password}`, returns `201` |
| `PUT` | `/api/users` | Bearer JWT | Update own `{email, password}`, returns `200` |
| `POST` | `/api/login` | — | Log in, returns user + `token` + `refresh_token` |
| `POST` | `/api/refresh` | Bearer refresh | Returns `{token}` (new 1-hour JWT) |
| `POST` | `/api/revoke` | Bearer refresh | Revokes the refresh token, returns `204` |
| `POST` | `/api/chirps` | Bearer JWT | Create `{body}`, returns `201` |
| `GET` | `/api/chirps` | — | List chirps (ascending by `created_at`); optional `?author_id=<uuid>` |
| `GET` | `/api/chirps/{chirpID}` | — | Get one chirp |
| `DELETE` | `/api/chirps/{chirpID}` | Bearer JWT | Delete own chirp, returns `204` |
| `POST` | `/api/polka/webhooks` | `ApiKey` header | Upgrade a user (`user.upgraded` event) |
| `GET` | `/admin/metrics` | — | HTML page with request count |
| `POST` | `/admin/reset` | — | Delete all users (**dev only**, else `403`) |
| `GET` | `/app/` | — | Static file server (project root) |

### Examples

```bash
# register
curl -X POST localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"email":"lane@example.com","password":"04234"}'

# log in
curl -X POST localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"lane@example.com","password":"04234"}'

# create a chirp
curl -X POST localhost:8080/api/chirps \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"body":"Hello, chirpy world"}'

# list chirps, filtered by author
curl "localhost:8080/api/chirps?author_id=$USER_ID"

# refresh
curl -X POST localhost:8080/api/refresh \
  -H "Authorization: Bearer $REFRESH_TOKEN"

# revoke (logout)
curl -X POST localhost:8080/api/revoke \
  -H "Authorization: Bearer $REFRESH_TOKEN"
```

### Webhook payload

```json
{
  "event": "user.upgraded",
  "data": {
    "user_id": "3311741c-680c-4546-99f3-fc9efac2036c"
  }
}
```

```bash
curl -X POST localhost:8080/api/polka/webhooks \
  -H "Authorization: ApiKey $POLKA_KEY" \
  -H "Content-Type: application/json" \
  -d '{"event":"user.upgraded","data":{"user_id":"..."}}'
```

### Status codes

| Code | When |
|---|---|
| `200` | Successful read / update / login |
| `201` | Resource created |
| `204` | Success, no body (delete, revoke, webhook) |
| `400` | Malformed JSON, invalid UUID, chirp too long |
| `401` | Missing/invalid/expired token, wrong password |
| `403` | Authenticated but not allowed (delete someone else's chirp, non-dev reset) |
| `404` | Resource not found |
| `500` | Server-side failure (DB down, hashing error) |

---

## Project layout

```
.
├── main.go                  # handlers, routing, bootstrap
├── internal/
│   ├── auth/                # Argon2id hashing, JWT, bearer-token parsing
│   └── database/            # ⚠️ generated by sqlc — do not edit
├── sql/
│   ├── schema/              # goose migrations (schema source of truth)
│   └── queries/             # hand-written SQL, compiled into Go by sqlc
├── sqlc.yaml
├── index.html               # served at /app/
└── assets/                  # static files (logo, etc.)
```

### Development workflow

```
change schema  →  new file in sql/schema/  →  goose up
change query   →  edit sql/queries/*.sql   →  sqlc generate
change handler →  main.go                  →  go build ./...
```

**Never edit an already-applied migration** — add a new one instead.

```bash
go build ./...          # compile
go vet ./...            # static checks
gofmt -w .              # format
go test ./...           # tests
goose up / status / down
sqlc generate
```

---

## Security notes

- Passwords are hashed with **Argon2id** (per-password random salt); plaintext is never stored.
- Access tokens are short-lived (1 hour) because **JWTs cannot be revoked**.
- Refresh tokens are stored in the database so they **can be revoked** (logout, lost device).
- Login returns the **same** `401 "Invalid email or password"` for "unknown email" and
  "wrong password" to prevent user enumeration.
- `POST /api/chirps` takes the author **from the JWT**, never from the request body.
- `DELETE /api/chirps/{id}` checks ownership and returns `403` otherwise.
- `POST /admin/reset` is gated behind `PLATFORM=dev`.
- `.env` is git-ignored.

---

## License

MIT
