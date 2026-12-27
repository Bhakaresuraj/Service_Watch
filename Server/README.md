# ServiceWatch — Backend (Go)

Three programs share the same code:

| Command | Purpose |
|---|---|
| `go run ./cmd/migrate` | Create / update database tables |
| `go run ./cmd/api` | REST API for the frontend |
| `go run ./cmd/worker` | Monitoring Engine + Notification Engine |

Setup: copy `.env.example` to `.env`, set `DATABASE_URL` and `JWT_SECRET`, run `go mod tidy` once.
See the root `README.md` and `docs/PROJECT_GUIDE.md` for details.

Layers (top to bottom): `handlers` → `services` → `repositories` → PostgreSQL.
