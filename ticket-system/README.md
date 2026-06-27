# Ticket System (Go)

A small backend service where a user can register, log in, create tickets,
view only their own tickets, and move a ticket through a fixed status
workflow (`open → in_progress → closed`, no reopening).

Built for the Backend Intern Two-Day Project assignment.

## Tech stack

- **Go 1.22** (standard library `net/http`, using its built-in
  method+path-pattern routing — no web framework needed)
- **JWT** auth via `github.com/golang-jwt/jwt/v5`
- **bcrypt** password hashing via `golang.org/x/crypto/bcrypt`
- **In-memory storage**, guarded by a `sync.RWMutex` (allowed by the
  assignment scope; no DB setup required to run or grade this)
- Dependencies are **vendored** (`vendor/` directory committed), so
  `go build` / `docker build` work with no network access at all.

## Project layout

```
.
├── main.go                        # wiring: routes, middleware, server start
├── internal/
│   ├── auth/                      # JWT issue/verify, bcrypt hash/check
│   ├── middleware/                 # Authorization: Bearer <token> middleware
│   ├── models/                     # User, Ticket, status state machine
│   ├── store/                      # thread-safe in-memory data store
│   └── handlers/                   # HTTP handlers (auth + tickets)
├── Dockerfile
├── .env.example
└── vendor/                         # vendored dependencies
```

## Running locally (without Docker)

```bash
go run .
```

The server starts on port `8080` (override with `PORT` env var).

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

## Running with Docker (required local run contract)

```bash
docker build -t ticket-system .
docker run -p 8080:8080 ticket-system
curl http://localhost:8080/health
```

Expected response:

```json
{"status": "ok"}
```

To set a custom JWT secret when running the container:

```bash
docker run -p 8080:8080 -e JWT_SECRET=your-long-random-secret ticket-system
```

## Environment variables

See `.env.example`.

| Variable     | Required | Default                          | Purpose                          |
|--------------|----------|-----------------------------------|-----------------------------------|
| `JWT_SECRET` | Recommended | insecure dev fallback          | Signs/verifies JWTs               |
| `PORT`       | No       | `8080`                            | HTTP listen port                  |

## API

All responses are JSON. Protected endpoints require:
`Authorization: Bearer <token>`

| Method | Endpoint                | Auth | Purpose                          |
|--------|--------------------------|------|------------------------------------|
| GET    | `/health`                | No   | Health check                       |
| POST   | `/auth/register`         | No   | Register a user                    |
| POST   | `/auth/login`            | No   | Log in, returns a JWT               |
| POST   | `/tickets`               | Yes  | Create a ticket                     |
| GET    | `/tickets`               | Yes  | List the caller's own tickets       |
| GET    | `/tickets/{id}`          | Yes  | Get one of the caller's own tickets |
| PATCH  | `/tickets/{id}/status`   | Yes  | Update status of an owned ticket    |

### POST /auth/register

```json
// request
{ "email": "alice@example.com", "password": "password123" }

// 201 response
{
  "token": "<jwt>",
  "user": { "id": "...", "email": "alice@example.com" }
}
```

Validation: email must look like an email; password must be ≥ 8 characters.
Returns `409` if the email is already registered.

### POST /auth/login

```json
// request
{ "email": "alice@example.com", "password": "password123" }

// 200 response
{
  "token": "<jwt>",
  "user": { "id": "...", "email": "alice@example.com" }
}
```

Returns `401` for either a wrong password or an unknown email (same message
for both, so login can't be used to enumerate registered emails).

### POST /tickets

```json
// request
{ "title": "Login bug", "description": "Cannot log in on mobile" }

// 201 response
{
  "id": "...",
  "owner_id": "...",
  "title": "Login bug",
  "description": "Cannot log in on mobile",
  "status": "open",
  "created_at": "...",
  "updated_at": "..."
}
```

`title` is required; `description` is optional.

### GET /tickets

Returns a JSON array of only the caller's own tickets (empty array `[]` if
none).

### GET /tickets/{id}

Returns the ticket if the caller owns it. Returns `404` (not `403`) if the
ticket doesn't exist **or** belongs to someone else — this is intentional,
so a non-owner can't tell the difference between "no such ticket" and
"that ticket belongs to someone else."

### PATCH /tickets/{id}/status

```json
{ "status": "in_progress" }
```

Allowed status values: `open`, `in_progress`, `closed`.

Allowed transitions:

```
open -> in_progress -> closed
```

- Skipping a step (e.g. `open -> closed` directly), moving backwards, or
  re-submitting the current status all return `400` with a message
  describing the invalid transition.
- A `closed` ticket can never move to any other status.
- Same `404`-for-everything-not-owned behavior as `GET /tickets/{id}`.

## Auth design notes

- Passwords are hashed with bcrypt (default cost) before storage; the
  plaintext password is never stored or logged.
- JWTs are signed with HS256 and carry the user ID + email, expiring after
  24 hours.
- The `Authorization` header must be exactly `Bearer <token>`. Missing,
  malformed, or invalid/expired tokens all return `401`.
- Ownership is enforced at the store layer, not just in handlers, so every
  ticket read/write is checked against the authenticated user's ID.

## Assumptions

- **Storage**: in-memory, as explicitly allowed by the assignment's scope
  section. Data does not persist across restarts. The `store` package is
  written behind a small interface-like struct so it could be swapped for
  Postgres/SQLite later without touching handler logic.
- **Status transition on no-op**: submitting the ticket's current status
  again (e.g. `closed -> closed`) is treated as an invalid request (`400`),
  since the spec describes only forward transitions and doesn't define a
  same-status update as a transition.
- **404 vs 403 for non-owned tickets**: chosen deliberately (see above) to
  avoid leaking ticket existence to non-owners; the assignment doesn't
  specify which to use.
- **JWT_SECRET**: falls back to an insecure development default if unset,
  purely so the service is runnable out of the box. Any real deployment
  should set this explicitly (see `.env.example`).
- **Port**: defaults to `8080` per the required local run contract, but
  honors a `PORT` env var since some free hosting platforms inject their
  own port at runtime.

## Deployment

Deploy the Docker image to any free-tier platform that supports
Docker/Go (e.g. Fly.io, Render, Railway). After deploying:

1. Confirm `GET /health` is publicly reachable and returns `{"status":"ok"}`.
2. Add the deployed base URL below.

**Deployed URL:** _add after deploying_
**Health check URL:** _add after deploying_ (e.g. `https://<your-app>/health`)
