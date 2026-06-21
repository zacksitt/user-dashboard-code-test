# Managing User Records App

Full-stack user management system with a **Go + Gin** REST API, **GORM + PostgreSQL** for users, **MongoDB** for audit logs, and a **React + Ant Design** admin UI.

## Quick start (Docker — full stack)

```bash
cp api/.env.example api/.env
cp frontend/.env.example frontend/.env

docker compose up -d --build
docker compose run api /app/seed
```

| Service  | URL |
|----------|-----|
| Frontend | http://localhost:3000 |
| API      | http://localhost:8080/api/v1 |
| Login    | `admin@example.com` / `changeme` (seeded as `SUPERADMIN`) |

## Local development (API on host, DBs in Docker)

```bash
cp api/.env.local.example api/.env
cp frontend/.env.example frontend/.env

docker compose up -d postgres mongo
make seed

# One-time: go install github.com/air-verse/air@latest  (ensure $(go env GOPATH)/bin is on PATH)
make api-dev                                 # auto-restarts on .go changes
cd frontend && npm install && npm run dev   # http://localhost:5173
```

## Makefile targets

| Command | Description |
|---------|-------------|
| `make up` | Build and start all services |
| `make down` | Stop all services |
| `make seed` | Seed PostgreSQL users and MongoDB audit logs |
| `make seed-bulk` | Seed ~1000 bulk users for pagination/load testing |
| `make test` | Run backend unit tests with coverage report |
| `make api-dev` | Start API with live reload ([Air](https://github.com/air-verse/air)) |
| `make frontend-dev` | Start Vite dev server |

## API overview

Base path: `/api/v1`

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/auth/login` | No | Login with email/password |
| GET | `/auth/me` | Yes | Current user profile (includes `role`) |
| GET | `/users` | Yes | List users (`?page=1&limit=20&search=...`) — requires `ADMIN` or `SUPERADMIN` |
| GET | `/users/:id` | Yes | Get user by ID |
| POST | `/users` | Yes | Create user (default role `ADMIN`) |
| PUT | `/users/:id` | Yes | Update user; superadmin may promote `ADMIN` → `SUPERADMIN` |
| DELETE | `/users/:id` | Yes | Soft delete user |
| GET | `/logs` | Yes | List audit logs — **`SUPERADMIN` only** |
| GET | `/logs/:id` | Yes | Audit log detail — **`SUPERADMIN` only** |

All responses use a uniform envelope: `{ "code": "0000", "message": "success", "data": ... }`. `"0000"` is the only success code.

## Environment variables

### Backend — which file to use?

| Scenario | Copy this file to `api/.env` | `DB_HOST` | `DB_PORT` | `MONGODB_URI` |
|----------|------------------------------|-----------|-----------|---------------|
| Docker full stack (`docker compose up`) | `api/.env.example` | `postgres` | `5432` | `mongodb://app:app@mongo:27017/?authSource=admin` |
| Local API + Docker DBs | `api/.env.local.example` | `localhost` | `5433` | `mongodb://app:app@localhost:27018/?authSource=admin` |

Host ports are defined in `docker-compose.yml`: Postgres **5433**, MongoDB **27018** (avoids clashing with local Postgres on 5432).

### Database client connections

**PostgreSQL**

| Field | Value |
|-------|--------|
| Host | `127.0.0.1` |
| Port | `5433` |
| Database | `user_dashboard` |
| User / Password | `app` / `app` |

**MongoDB**

URI for **MongoDB Compass**:

```
mongodb://app:app@127.0.0.1:27018/user_dashboard?authSource=admin&directConnection=true
```

| Field | Value |
|-------|--------|
| Host | `127.0.0.1` |
| Port | `27018` |
| Username / Password | `app` / `app` |
| Authentication Database | **`admin`** (not `user_dashboard`) |

| Variable | Description |
|----------|-------------|
| `JWT_SECRET` | Required; use a strong random string in production |
| `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD` / `SEED_ADMIN_ROLE` | Bootstrap admin credentials and role (`SUPERADMIN` default) |
| `DB_*` | PostgreSQL connection — see table above for host/port per scenario |
| `MONGODB_*` | MongoDB connection — see table above for URI per scenario |
| `LOG_CHANNEL_BUFFER` / `LOG_WORKER_COUNT` | Async audit log pipeline |
| `CORS_ALLOWED_ORIGINS` | Allowed frontend origins |

**Frontend** (`frontend/.env.example`):

| Variable | Description |
|----------|-------------|
| `VITE_API_BASE_URL` | API base URL (`http://localhost:8080/api/v1` for local dev; `/api/v1` for Docker/nginx) |

## Testing

```bash
cd api && go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

Or: `make test`

## Seeding

```bash
make seed
# or
docker compose run --rm api /app/seed

# Reset and re-seed
docker compose run --rm api /app/seed -reset
```

Creates 5 PostgreSQL users (admin + 4 sample users) and 10 MongoDB audit log documents.

### Bulk seed (pagination / load testing)

```bash
make seed-bulk
# or
docker compose run --rm api /app/seed-bulk

# Options: -count (default 1000), -batch (default 100), -domain (default example.com)
docker compose run --rm api /app/seed-bulk -count 500 -batch 50
```

Creates `bulk-user-0001@example.com` … `bulk-user-NNNN@example.com` (password `password123`). Idempotent — skips if the target count already exists. Requires `docker compose build api` first so `/app/seed-bulk` is present in the image.

## Architecture

- **PostgreSQL** — user records via GORM; soft delete via `status = DELETED`
- **MongoDB** — audit logs (`USER_CREATED`, `USER_UPDATED`, `USER_DELETED`)
- **Async logging** — buffered Go channel + worker goroutines; HTTP handlers do not block on MongoDB writes
- **JWT auth** — bcrypt password hashing; role-based access (`ADMIN`, `SUPERADMIN`)
- **Roles** — `ADMIN` manages users; `SUPERADMIN` also views audit logs and can promote admins (`ADMIN` → `SUPERADMIN` only; no downgrade)

## Project structure

```
user-dashboard/
├── api/
│   ├── cmd/
│   │   ├── server/main.go      # Thin entrypoint → app.New().Run()
│   │   ├── seed/main.go        # Admin + sample users + audit logs
│   │   └── seed-bulk/main.go   # Bulk user generator (default 1000)
│   ├── .env.example           # Docker Compose (DB_HOST=postgres, DB_PORT=5432)
│   └── .env.local.example     # Local dev (DB_HOST=localhost, DB_PORT=5433)
├── frontend/
├── doc/
├── docker-compose.yml
└── Makefile
```

## AI workflow

See [`doc/AI_WORKFLOW.md`](doc/AI_WORKFLOW.md) for AI-assisted development notes used during implementation. The full design is split across [`doc/TECHNICAL_DESIGN.md`](doc/TECHNICAL_DESIGN.md) (index) and topic-specific docs in `doc/`.
