# Infrastructure & Operations

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## Technology Stack

### 1 Backend

| Package | Purpose |
|---------|---------|
| `github.com/gin-gonic/gin` | HTTP router, middleware, JSON binding |
| `gorm.io/gorm` | ORM |
| `gorm.io/driver/postgres` | PostgreSQL driver for GORM |
| `go.mongodb.org/mongo-driver` | MongoDB client for logs |
| `github.com/golang-jwt/jwt/v5` | JWT issue and validation |
| `github.com/google/uuid` | UUID generation |
| `golang.org/x/crypto/bcrypt` | Password hashing |
| `github.com/joho/godotenv` | Local `.env` loading (dev only) |

### 2 Frontend

| Package | Purpose |
|---------|---------|
| `react`, `react-dom` | UI framework |
| `vite` | Dev server and build |
| `react-router-dom` | Client routing |
| `antd` | Admin UI components and data table |
| `axios` | HTTP client |
| `dayjs` | Date formatting (Ant Design peer) |

### 3 Infrastructure

| Service | Image | Host port | Notes |
|---------|-------|-----------|-------|
| PostgreSQL | `postgres:16-alpine` | 5433 → 5432 | Avoids clash with local Postgres on 5432 |
| MongoDB | `mongo:7` | 27018 → 27017 | Auth enabled (`app` / `app`, `authSource=admin`) |
| API | Custom Dockerfile (Go multi-stage) | 8080 | Healthcheck on `GET /health` |
| Frontend | Custom Dockerfile (Node build + nginx) | 3000 | Waits for healthy API |

### 4 Environment variables

**Backend (`api/.env`):**

```env
APP_PORT=8080
APP_ENV=development
GIN_MODE=debug

# PostgreSQL (GORM)
DB_HOST=postgres
DB_PORT=5432
DB_USER=app
DB_PASSWORD=app
DB_NAME=user_dashboard
DB_SSLMODE=disable

# MongoDB (Docker network)
MONGODB_URI=mongodb://app:app@mongo:27017/?authSource=admin
MONGODB_DATABASE=user_dashboard
MONGODB_LOG_COLLECTION=user_logs

# Auth
JWT_SECRET=<random-64-char-string>
JWT_EXPIRY_HOURS=24

# Seed
SEED_ADMIN_EMAIL=admin@example.com
SEED_ADMIN_PASSWORD=changeme
SEED_ADMIN_ROLE=SUPERADMIN

# Async logging
LOG_CHANNEL_BUFFER=1024
LOG_WORKER_COUNT=2

# CORS (React dev)
CORS_ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
```

**Frontend (`frontend/.env`):**

```env
VITE_API_BASE_URL=http://localhost:8080/api/v1
```

---

## Docker Compose

```yaml
services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: app
      POSTGRES_DB: user_dashboard
    ports:
      - "5433:5432"   # host 5433 avoids clash with local Postgres
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U app -d user_dashboard"]
      interval: 5s
      timeout: 5s
      retries: 5

  mongo:
    image: mongo:7
    environment:
      MONGO_INITDB_ROOT_USERNAME: app
      MONGO_INITDB_ROOT_PASSWORD: app
    ports:
      - "27018:27017"
    volumes:
      - mongo_data:/data/db
    healthcheck:
      test: ["CMD", "mongosh", "--quiet", "-u", "app", "-p", "app",
             "--authenticationDatabase", "admin", "--eval", "db.adminCommand('ping').ok"]
      interval: 5s
      timeout: 5s
      retries: 5

  api:
    build: ./api
    ports:
      - "8080:8080"
    env_file: ./api/.env
    depends_on:
      postgres:
        condition: service_healthy
      mongo:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/health"]
      interval: 5s
      timeout: 5s
      retries: 10
      start_period: 10s
    restart: on-failure

  frontend:
    build: ./frontend
    ports:
      - "3000:80"
    depends_on:
      api:
        condition: service_healthy
    restart: on-failure

volumes:
  postgres_data:
  mongo_data:
```

**Startup order:** `docker compose up -d --build` → API runs GORM AutoMigrate → `make seed` → frontend served via nginx (dynamic upstream resolver for `api`).

**Local API against Docker DBs:** copy `api/.env.local.example` to `api/.env` (`DB_HOST=localhost`, `DB_PORT=5433`, `MONGODB_URI=mongodb://app:app@localhost:27018/?authSource=admin`).

---

## Seeding & Sample Data

### 1 Seed command

```bash
make seed
# or
docker compose run --rm api /app/seed

# Reset and re-seed
docker compose run --rm api /app/seed -reset
```

**Users (PostgreSQL via GORM):** minimum 5 records:

1. Bootstrap admin (from `SEED_ADMIN_*` env, default role `SUPERADMIN`)
2. Four additional users with varied names/emails (role `ADMIN`)

**User logs (MongoDB):** minimum 10 records covering `USER_CREATED`, `USER_UPDATED`, `USER_DELETED`.

### 2 Bulk seed command

For pagination and load testing (~1000 users):

```bash
make seed-bulk
# or
docker compose run --rm api /app/seed-bulk
```

| Flag | Default | Description |
|------|---------|-------------|
| `-count` | `1000` | Target number of bulk users |
| `-batch` | `100` | Insert batch size |
| `-domain` | `example.com` | Email domain |

Creates `bulk-user-0001@domain`, `bulk-user-0002@domain`, … (password `password123`). Idempotent — skips when the target count already exists. Built into the API Docker image as `/app/seed-bulk` alongside `/app/seed`.

### 3 Idempotency

- Upsert admin by email on each seed run.
- Optional `--reset` flag truncates `users` table and `user_logs` collection.

---

## Security Considerations

| Topic | Mitigation |
|-------|------------|
| Input validation | `name` 1–100 chars, sanitized; `email` 3–100 chars, valid format, lowercased — see [Data Models §1.1](./DATA_MODELS.md#11-input-validation-name-email) |
| Password storage | bcrypt only; min length 8 on create/update |
| JWT secret | Strong random value via env; never committed |
| CORS | Restrict `CORS_ALLOWED_ORIGINS` to frontend URL |
| RBAC | `RequireRole` middleware on `/users` and `/logs`; role promotion rules in service layer |
| SQL injection | GORM parameterized queries |
| XSS | React auto-escaping; sanitize any rich text if added later |
| Secrets | `.env` in `.gitignore`; use `.env.example` templates |
| Rate limiting | Gin middleware on `/auth/login` (recommended) |

---

## Local Development Setup

```bash
# 1. Clone and configure env
cp api/.env.example api/.env
cp frontend/.env.example frontend/.env

# 2. Start full stack
docker compose up -d --build

# 3. Seed data (first run)
make seed

# 4. Access
#    Frontend: http://localhost:3000
#    API:      http://localhost:8080/api/v1
#    Login:    admin@example.com / changeme
```

**Frontend hot reload (without Docker):**

```bash
cd frontend && npm install && npm run dev   # http://localhost:5173
cd api && go run cmd/server/main.go         # http://localhost:8080
```

---

