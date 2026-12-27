# ServiceWatch — Website & API Health Monitoring Platform

ServiceWatch checks your websites and APIs on a schedule, records response times,
opens an **incident** when a service stays down, and sends **email alerts** on failure and recovery.

**Tech stack:** React (Vite) · Go · PostgreSQL

![Architecture](docs/architecture.png)

## Features

- Register / login with JWT authentication (passwords hashed with bcrypt)
- Add, edit, pause and delete monitored services
- Periodic HTTP/HTTPS checks with a **bounded concurrent worker pool**
- Failure / recovery **thresholds** (default: 3 failures → DOWN, 2 successes → UP)
- Automatic incident creation and resolution
- Email alerts with retry + exponential backoff (printed to the console if SMTP is not configured)
- Dashboard, response-time chart, check history, incident history, alert preferences
- SSRF protection (private / internal addresses cannot be monitored)

## Project structure

```
Service_Watch-Development/
├── Server/                 Go backend
│   ├── cmd/api/            REST API program
│   ├── cmd/worker/         Monitoring + Notification engines
│   ├── cmd/migrate/        Creates the database tables
│   ├── migrations/         SQL files for the 6 tables
│   └── internal/           handlers, services, repositories, models,
│                           middleware, monitoring, notifications, utils
├── frontend/               React app
└── docs/                   Architecture picture + PROJECT_GUIDE.md
```

Read **[docs/PROJECT_GUIDE.md](docs/PROJECT_GUIDE.md)** for a full explanation of every part.

## Requirements

- Go 1.22 or newer
- Node.js 20 or newer
- PostgreSQL 13 or newer

## Setup and run

### 1. Database

```sql
CREATE DATABASE servicewatch;
```

### 2. Backend

```bash
cd Server
cp .env.example .env        # then edit .env: DATABASE_URL and JWT_SECRET
go mod tidy                 # downloads the new dependencies (jwt, bcrypt)
go run ./cmd/migrate        # creates the tables (safe to run again)

go run ./cmd/api            # terminal 1: REST API on :8080
go run ./cmd/worker         # terminal 2: monitoring + notification engines
```

> **Testing on your own PC?** Set `ALLOW_PRIVATE_TARGETS=true` in `.env` so you can monitor
> `http://localhost:...` services. Keep it `false` anywhere else.
>
> If you already created the tables with `goose`, skip `go run ./cmd/migrate`.

### 3. Frontend

```bash
cd frontend
npm install
npm run dev                 # http://localhost:5173
```

Open http://localhost:5173, create an account and add a service.
The first check runs within a few seconds.

## Email alerts

By default (`SMTP_HOST` empty) alert emails are **printed in the worker terminal** — ideal for demos.
For real emails fill the `SMTP_*` values in `.env` (for example Gmail with an
[app password](https://support.google.com/accounts/answer/185833), host `smtp.gmail.com`, port `587`).

## Run the tests

```bash
cd Server
go test ./...                                   # unit tests (repository tests need a DB, see below)
TEST_DATABASE_URL="postgres://postgres:password@localhost:5432/servicewatch?sslmode=disable" go test ./...
cd ../frontend && npm run lint && npm run build
```

## API overview

| Method | URL | Description |
|---|---|---|
| POST | `/api/auth/register` | Create account, returns token |
| POST | `/api/auth/login` | Log in, returns token |
| GET | `/api/auth/me` | Current user |
| GET | `/api/dashboard` | Summary numbers |
| GET / POST | `/api/services` | List / create services |
| GET / PUT / DELETE | `/api/services/{id}` | One service |
| GET | `/api/services/{id}/health-checks?limit=50` | Check history |
| GET | `/api/services/{id}/incidents` | Incidents of a service |
| GET | `/api/incidents?status=OPEN` | All incidents |
| GET | `/api/notifications` | Alert history |
| GET / PUT | `/api/settings` | Alert preferences |

All `/api` routes except register and login need the header `Authorization: Bearer <token>`.

## Not included yet

Docker, Docker Compose, Nginx, GitHub Actions and AWS deployment (planned as the next phase).
