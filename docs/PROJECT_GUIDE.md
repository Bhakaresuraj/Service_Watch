# ServiceWatch — Project Guide

This guide explains **what each part does, why it exists, and how the parts talk to each other**.
Read it from top to bottom once, then use it as a reference.

---

## 1. The big picture

ServiceWatch has **four running parts** (matching your architecture diagram):

```
 Browser ──► React app ──REST/JSON──► Go API ──► PostgreSQL ◄── Go Worker ──► Websites / APIs
 (user)     (frontend)    (+JWT)    (cmd/api)                  (cmd/worker)    (being monitored)
                                                                   │
                                                                   └──► Email (SMTP)
```

| Part | Folder | Job |
|---|---|---|
| Frontend | `frontend/` | Screens the user sees |
| Backend API | `Server/cmd/api` | Login, manage services, show data |
| Worker | `Server/cmd/worker` | Runs checks, creates incidents, sends emails |
| Database | `Server/migrations` | Stores everything |

**Why is the worker a separate program?** The API must answer users quickly. Checking hundreds of
websites (some slow) is background work, so it runs on its own. Both programs only talk to each
other **through the database** — the API writes services, the worker reads them and writes results.

---

## 2. What happens when… (follow the data)

### A. A user registers
1. `Register.jsx` sends `POST /api/auth/register {name, email, password}`.
2. `routes.go` sends it to `AuthHandler.Register` (handler = HTTP only).
3. `AuthService.Register` (service = business rules) validates input, **hashes the password with bcrypt**,
   saves the user via `UserRepository`, creates default alert settings, and creates a **JWT token**.
4. The token goes back to the browser, which stores it in `localStorage`.

### B. A user adds a service
1. Form → `POST /api/services` with the token in the `Authorization` header.
2. `middleware.Auth` verifies the token and stores the user id in the request.
3. `ServiceManager.Create` validates the URL (http/https only, no private addresses), applies defaults
   (60 s interval, 10 s timeout, 3 failures, 2 recoveries) and saves it with status `UNKNOWN`.

### C. The worker checks it (the heart of the project)
Every 5 seconds the **scheduler** asks the database: *"which enabled services are due?"*
(never checked, or `last_checked_at + interval` has passed). For each one:

```
Scheduler ──► job queue (channel) ──► 10 workers (goroutines) ──► process()
```

`process()` in `monitoring/engine.go` follows the algorithm from your slides:

1. **Check** – `Checker` sends an HTTP GET with a timeout. Status 200–399 = `UP`, anything else = `DOWN`.
2. **Save** – insert a row in `health_checks` (status, HTTP code, response time, error).
3. **Evaluate** – load the latest results and call `Evaluate()` (see section 5).
4. **Update** – store the new status and `last_checked_at` on the service.
5. **Incident** – if status became `DOWN`: create an incident. If it went `DOWN → UP`: resolve it.
6. **Notify** – insert a `PENDING` row in `notifications` (only if the user's settings allow it).

### D. The notification engine sends the email
Every 10 seconds `notifications/processor.go`:
1. loads `PENDING` notifications,
2. builds the email text and sends it (SMTP, or prints it if SMTP is not configured),
3. on success → `SENT`; on failure → retry after 1 min, 2 min, 4 min… and after 3 attempts → `FAILED`.

### E. The dashboard shows it
`Dashboard.jsx` calls `GET /api/dashboard` and `GET /api/services` every 10 seconds (`usePolling.js`).

---

## 3. Backend folder map (`Server/`)

```
cmd/
  api/main.go        Starts the HTTP server. Creates repositories → services → handlers → routes.
  worker/main.go     Starts the two engines in two goroutines. Stops cleanly on Ctrl+C.
  migrate/main.go    Applies the SQL files.
migrations/          6 SQL files (users, services, health_checks, incidents, notifications, user_settings)
internal/
  config/            Reads .env (port, database, secrets, SMTP...)
  database/          postgres.go = connection pool, migrate.go = migration runner
  models/            Plain structs (User, Service, HealthCheck, Incident, ...)
  repositories/      All SQL lives here. One file per table.
  services/          Business rules: validation, defaults, ownership checks
  handlers/          Read the HTTP request, call a service, write JSON
  middleware/        Auth (JWT), CORS, logging, panic recovery
  routes/            Maps URLs to handlers
  monitoring/        checker.go, evaluator.go, engine.go
  notifications/     mailer.go (SMTP / console), processor.go (retry logic, email text)
  utils/             JWT, bcrypt, validation, SSRF check, JSON helpers
```

### The layering rule
```
Handler  →  Service  →  Repository  →  PostgreSQL
```
Each layer only calls the one below it. That is why the code is easy to test and change:
- To change a URL or JSON format → handler.
- To change a rule (e.g. max 50 services) → service.
- To change SQL → repository.

---

## 4. Database (6 tables)

```
users ──< services ──< health_checks
  │           └──────< incidents ──< notifications >── users
  └── user_settings (1 row per user)
```

| Table | Key idea |
|---|---|
| `users` | email is UNIQUE; stores only the bcrypt **hash** |
| `services` | URL + settings + `current_status` (UNKNOWN / UP / DOWN) + `last_checked_at` |
| `health_checks` | One row per check → this is the history used for charts |
| `incidents` | `OPEN` or `RESOLVED`. A database rule allows **only one OPEN incident per service** |
| `notifications` | PENDING / SENT / FAILED with `retry_count` and `next_retry_at` |
| `user_settings` | Which alert emails the user wants |

`ON DELETE CASCADE` means deleting a service automatically deletes its history and incidents.

Old health checks are deleted after 30 days (`RETENTION_DAYS`) by the worker.

---

## 5. Key concepts explained simply

**JWT (JSON Web Token).** After login the server gives the browser a signed text token containing the
user id. The browser sends it with every request. The server checks the signature, so it does not need
to look up a session. Without the secret (`JWT_SECRET`) nobody can forge a token.
Code: `utils/jwt.go`, `middleware/auth.go`.

**bcrypt.** A one-way, slow hashing function for passwords. Even if the database leaks, passwords
cannot be read. Code: `utils/password.go`.

**Ownership checks.** Every service query includes `WHERE id = $1 AND user_id = $2`.
So user B asking for user A's service gets "not found". Code: `repositories/service_repository.go`.

**Goroutines + worker pool.** A goroutine is a very light thread. The engine starts a **fixed number**
(10) of worker goroutines that read jobs from a channel (a queue). A slow website blocks only one
worker, and the number of simultaneous checks is **bounded**, so the server is never overloaded.
An "in-flight" map prevents the same service from being checked twice at the same time.
Code: `monitoring/engine.go`.

**Thresholds (`monitoring/evaluator.go`).** One failed request should not trigger an alert.
- `UP` → `DOWN` only after **N failures in a row** (failure threshold).
- `DOWN` → `UP` only after **M successes in a row** (recovery threshold).
- A new service becomes `UP` after its first success.

This pure function is easy to test — see `evaluator_test.go`.

**SSRF protection.** Attack idea: a user adds `http://169.254.169.254/...` (cloud secrets) or
`http://localhost/admin` and makes *our server* call it. Defense (2 layers):
1. When adding a service, reject `localhost` and private IP addresses (`utils/validate.go`).
2. When connecting, check the **real resolved IP** and refuse private ranges (`monitoring/checker.go`).
   This also stops DNS tricks and redirects.

**Retry with exponential backoff.** If email sending fails, wait 1 min, then 2, then 4 — so a
temporary SMTP problem does not lose alerts and does not hammer the mail server.

**Graceful shutdown.** On Ctrl+C the API finishes running requests and the worker finishes running
checks before exiting (`signal.NotifyContext`, `server.Shutdown`).

---

## 6. REST API reference

All responses are JSON. Errors look like `{"error": "message"}`.
Status codes: 200/201 success · 400 bad input · 401 not logged in · 403 limit reached ·
404 not found · 409 email already used · 500 server error.

| Method | URL | Body | Returns |
|---|---|---|---|
| POST | `/api/auth/register` | name, email, password | token + user |
| POST | `/api/auth/login` | email, password | token + user |
| GET | `/api/auth/me` | – | user |
| GET | `/api/dashboard` | – | totals, avg response, open incidents |
| GET | `/api/services` | – | list (with last response time) |
| POST | `/api/services` | name, url, [interval, timeout, thresholds] | created service |
| GET | `/api/services/{id}` | – | service |
| PUT | `/api/services/{id}` | any field to change, `is_enabled` to pause | updated service |
| DELETE | `/api/services/{id}` | – | 204 |
| GET | `/api/services/{id}/health-checks?limit=50` | – | newest checks first |
| GET | `/api/services/{id}/incidents` | – | incidents |
| GET | `/api/incidents?status=OPEN` | – | incidents of all your services |
| GET | `/api/notifications` | – | alert history |
| GET / PUT | `/api/settings` | 3 booleans | alert preferences |
| GET | `/health`, `/ready` | – | liveness / database check (no login) |

Try it without the UI:
```bash
curl -X POST localhost:8080/api/auth/login -d '{"email":"a@b.com","password":"password123"}'
curl localhost:8080/api/services -H "Authorization: Bearer <token>"
```

---

## 7. Frontend folder map (`frontend/src/`)

```
main.jsx             Starts React, wraps the app in Router + AuthProvider
App.jsx              The list of pages (routes). ProtectedLayout blocks users who are not logged in
api.js               The ONLY place that calls the backend (adds the token, handles errors)
auth.jsx             Login state shared by all pages (useAuth)
utils.js             Date/duration formatting
index.css            All styling (colors are CSS variables at the top)
components/
  Layout.jsx         Sidebar + top bar
  StatusBadge.jsx    Green/red/yellow pill
  ResponseChart.jsx  Line chart drawn with plain SVG (no library)
  usePolling.js      "Load now and every 10 s" hook
pages/
  Home, Login, Register
  Dashboard          4 stat cards + recent services
  Services           Table with search, filter, edit, pause, delete
  ServiceForm        Same form for Add and Edit
  ServiceDetail      Status, chart, recent checks, incidents
  Incidents          Incident list + email alert history
  Settings           Alert preferences
```

React ideas used: **components**, **state** (`useState`), **effects** (`useEffect` for loading data),
**context** (login state), **routing** (`react-router-dom`).

---

## 8. Configuration (`Server/.env`)

| Variable | Meaning | Default |
|---|---|---|
| `DATABASE_URL` | PostgreSQL connection string | required |
| `JWT_SECRET` | Secret for signing tokens (16+ chars) | required |
| `FRONTEND_URL` | React address (CORS + email links) | http://localhost:5173 |
| `ALLOW_PRIVATE_TARGETS` | Allow localhost targets (dev only) | false |
| `CHECK_WORKERS` | Size of the worker pool | 10 |
| `SCHEDULER_SECONDS` | How often to look for due services | 5 |
| `RETENTION_DAYS` | Keep history this long | 30 |
| `SMTP_*` | Mail server; empty = print emails to console | empty |

---

## 9. How to see it working (5-minute demo)

1. Run API, worker, frontend (see README). Set `ALLOW_PRIVATE_TARGETS=true`.
2. Start a tiny test server: `python3 -m http.server 9001`
3. In the app add a service: URL `http://127.0.0.1:9001/`, interval `10`, failure threshold `2`, recovery `2`.
4. After ~10 s it turns **Healthy**.
5. Stop the Python server (Ctrl+C). After ~20 s it turns **Down**, an incident opens and the worker
   terminal prints the alert email.
6. Start the Python server again. After ~20 s it is **Healthy**, the incident is **Resolved** and a recovery email is printed.

---

## 10. What was tested

- Go unit tests: status evaluation rules, URL/SSRF validation, JWT, passwords, HTTP checker (up, 500, timeout, blocked private IP), email text.
- Repository tests (your existing ones) against a real PostgreSQL.
- Full end-to-end run: register → add service → outage → incident + email → recovery → resolved incident.
- Frontend: lint, production build, and a UI journey test against the live API.

---

## 11. Likely viva questions

- **Why Go for the worker?** Goroutines and channels make concurrent checking simple and cheap.
- **Why thresholds?** To avoid false alarms from one-off failures.
- **Why separate API and worker?** Slow background work must not slow down user requests; each can be scaled separately.
- **How is the user's data protected?** JWT auth, bcrypt hashes, ownership checks in every query, input validation, SSRF protection.
- **What stops duplicate incidents?** A unique database index: one OPEN incident per service.
- **What if email sending fails?** It is retried with backoff and finally marked FAILED; the status is visible in the UI.
- **What if the worker restarts?** All state is in PostgreSQL, so it simply continues.
- **Limitations / future work:** one worker instance (two workers could send an email twice), HTTP checks only, no rate limiting on login — see Future Scope slide (TCP/DNS checks, SSL expiry, Slack/SMS alerts, multi-region).

---

## 12. Next phase (not done yet)

Dockerfiles, Docker Compose (api + worker + frontend + postgres), Nginx reverse proxy, GitHub Actions CI/CD, AWS hosting.
The project is already prepared for it: all settings come from environment variables, and `/health` and `/ready` exist for health probes.
