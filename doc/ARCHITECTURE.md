# Architecture & Project Structure

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## Architecture

### 1 High-level diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                    React Admin UI  (port 5173 / 3000)                │
│  Login │ Users (search, pagination) │ Logs (superadmin) │ Create/Edit Form │
└───────────────────────────────┬─────────────────────────────────────┘
                                │ REST JSON  (Authorization: Bearer JWT)
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│              Go API Server — Gin  (port 8080)                        │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │ internal/app          composition root, router, lifecycle    │   │
│  └───────────────────────────────┬──────────────────────────────┘   │
│                                  │                                   │
│  ┌─────────────┐  ┌──────────────┴──────────────┐  ┌────────────┐ │
│  │ platform/   │  │ auth/          user/         │  │ audit/     │ │
│  │ JWT, CORS,  │  │ login, /me     CRUD handlers │  │ publisher  │ │
│  │ RBAC, config│  │ service        service       │  │ + log read │ │
│  └─────────────┘  └──────┬───────────────┬───────┘  └─────┬──────┘ │
│                          │               │                  │ async │
│                          ▼               ▼                  ▼       │
│                   ┌──────────────┐  ┌──────────────┐  ┌──────────┐ │
│                   │ user repo    │  │ audit repo   │  │ MongoDB  │ │
│                   │ (GORM)       │  │ (driver)     │  │ insert   │ │
│                   └──────┬───────┘  └──────────────┘  └──────────┘ │
└──────────────────────────┼──────────────────────────────────────────┘
                           │
                           ▼
                    ┌─────────────┐
                    │ PostgreSQL  │
                    │ (users)     │
                    └─────────────┘
```

### 2 Design principles

1. **API-first** — Gin serves JSON REST endpoints; React consumes them exclusively.
2. **Modular backend** — Feature packages (`auth`, `user`, `audit`) own their handlers, services, and persistence; shared infra lives in `platform/`. Gin handlers fulfil the controller role (no separate `controller/` package).
3. **Composition root** — `internal/app` wires databases, modules, middleware, and routes; `cmd/server/main.go` stays thin.
4. **Fail fast on auth** — JWT middleware rejects unauthenticated requests; `RequireRole` rejects unauthorized roles before handlers.
5. **Non-blocking audit trail** — CRUD succeeds even if the log queue is temporarily backlogged.
6. **Testability** — Interfaces for repositories and `audit.Publisher` enable mocks; tests live alongside each module.
7. **One-command local dev** — Docker Compose runs PostgreSQL, MongoDB, API, and frontend.

### 3 Backend module layout

| Package | Responsibility | Key types |
|---------|----------------|-----------|
| `internal/app` | Bootstrap DB connections, compose modules, register routes, graceful shutdown | `Application`, `New()`, `Run()` |
| `internal/platform/config` | Environment loading, DSN helpers | `Config` |
| `internal/platform/middleware` | JWT auth, CORS, role checks | `JWTAuth()`, `RequireRole()`, `CORS()`, `GetUserID()`, `GetRole()` |
| `internal/platform/apiresponse` | Uniform JSON envelope | `Success()`, `Error()`, `Created()` |
| `internal/platform/util` | JWT, bcrypt, input sanitize/validation | `JWTManager`, `PrepareName()`, `PrepareEmail()` |
| `internal/auth` | Login, `/auth/me` | `Module`, `Service`, `Handler`, `RegisterRoutes()` |
| `internal/user` | User CRUD, GORM model/repo | `Module`, `Service`, `Handler`, `Repository`, `Reader` |
| `internal/audit` | Async log publisher, Mongo repo, log read API | `Module`, `Publisher`, `ChannelPublisher`, `Repository`, `Handler`, `RegisterRoutes()` |

**Dependency rules:**

- `auth` → `user.Reader` (read-only user access; avoids import cycles)
- `user` → `audit.Publisher` (interface only)
- `platform` → no imports from feature modules
- `app` → all modules (composition only)

**Module wiring (startup):**

```go
auditMod, _ := audit.NewModule(mongoDB, cfg)
userMod := user.NewModule(db, auditMod.Publisher)
authMod := auth.NewModule(userMod.Repo, jwtManager)

v1 := r.Group("/api/v1")
jwtAuth := middleware.JWTAuth(jwtManager)
requireAdmin := middleware.RequireRole(user.RoleAdmin, user.RoleSuperAdmin)
requireSuperAdmin := middleware.RequireRole(user.RoleSuperAdmin)
auth.RegisterRoutes(v1, authMod.Handler, jwtAuth)
user.RegisterRoutes(v1, userMod.Handler, jwtAuth, requireAdmin)
audit.RegisterRoutes(v1, auditMod.Handler, jwtAuth, requireSuperAdmin)
```

---

## Project Structure

```
user-dashboard/
├── api/                              # Go backend (modular layout)
│   ├── cmd/
│   │   ├── server/main.go            # Thin entrypoint → app.New().Run()
│   │   ├── seed/main.go              # GORM + Mongo seed
│   │   └── seed-bulk/main.go         # Bulk user generator (default 1000)
│   ├── internal/
│   │   ├── app/
│   │   │   └── app.go                # Composition root: DB, modules, router, shutdown
│   │   ├── platform/                 # Shared infrastructure (no business rules)
│   │   │   ├── config/config.go
│   │   │   ├── apiresponse/response.go
│   │   │   ├── middleware/auth.go    # JWT + CORS + RequireRole
│   │   │   └── util/                 # jwt, password, sanitize, security
│   │   ├── auth/                     # Login + /auth/me
│   │   │   ├── dto.go
│   │   │   ├── errors.go
│   │   │   ├── service.go            # NewModule()
│   │   │   ├── handler.go
│   │   │   ├── request_bind.go
│   │   │   ├── routes.go
│   │   │   └── *_test.go
│   │   ├── user/                     # User CRUD
│   │   │   ├── model.go              # GORM model + DTOs
│   │   │   ├── repository.go         # GORM implementation
│   │   │   ├── service.go            # NewModule()
│   │   │   ├── handler.go
│   │   │   ├── request_bind.go
│   │   │   ├── routes.go
│   │   │   ├── errors.go
│   │   │   └── *_test.go
│   │   └── audit/                    # Async audit logging + read API
│   │       ├── model.go              # UserLog, LogEvent, event constants
│   │       ├── repository.go         # Mongo implementation (insert + list/get)
│   │       ├── publisher.go          # ChannelPublisher + workers
│   │       ├── handler.go            # GET /logs, GET /logs/:id
│   │       ├── routes.go
│   │       ├── module.go
│   │       └── publisher_test.go
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── frontend/                         # React admin UI
│   ├── src/
│   │   ├── api/                      # Axios client + endpoints
│   │   ├── components/               # AdminLayout, ProtectedRoute, RoleRoute, LogDetailModal
│   │   ├── pages/
│   │   │   ├── LoginPage.tsx
│   │   │   ├── UserListPage.tsx
│   │   │   ├── UserFormPage.tsx
│   │   │   └── LogListPage.tsx
│   │   ├── hooks/useAuth.tsx
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── Dockerfile
│   ├── package.json
│   └── vite.config.ts
├── doc/
│   ├── req.txt
│   ├── TECHNICAL_DESIGN.md           # Index (summary, scope, traceability)
│   ├── ARCHITECTURE.md
│   ├── DATA_MODELS.md
│   ├── AUTHENTICATION.md
│   ├── API_CONTRACT.md
│   ├── FRONTEND.md
│   ├── AUDIT_LOGGING.md
│   ├── INFRASTRUCTURE.md
│   ├── TESTING.md
│   └── AI_WORKFLOW.md
├── docker-compose.yml
├── Makefile
└── README.md
```

---

