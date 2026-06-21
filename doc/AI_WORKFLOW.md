# AI Workflow

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## AI-Driven Workflows

Document AI usage for assessment deliverable **D4**:

| Phase | AI tool | Usage |
|-------|---------|-------|
| Design | Cursor | Technical design, API contracts, Docker Compose |
| Backend | Cursor Agent | Modular Go API (`auth`, `user`, `audit`, `platform`, `app`); GORM + JWT middleware |
| Frontend | Cursor Agent | React pages, Ant Design table/forms |
| Testing | Cursor | Table-driven Go test stubs; human review |
| Documentation | Cursor | README and design docs in `doc/` |

**Human oversight:** All AI-generated code is reviewed, tested, and adjusted before commit.

---

## Implementation Phases

| Phase | Deliverable | Status |
|-------|-------------|--------|
| 1 | Docker Compose (Postgres, Mongo, API, frontend) | Done |
| 2 | GORM models, AutoMigrate, config | Done |
| 3 | Gin auth (login, JWT middleware) | Done |
| 4 | User CRUD handlers + GORM repository | Done |
| 5 | Async audit publisher + Mongo worker | Done |
| 6 | React admin UI (login, table, forms) | Done |
| 7 | Seed script | Done |
| 8 | Unit tests | Done |
| 9 | README, AI workflow doc, polish | Done |
| 10 | Backend refactor to modular layout (`auth`, `user`, `audit`, `platform`, `app`) | Done |
| 11 | User list search, server-side pagination, bulk seed command | Done |
| 12 | User roles (`ADMIN` / `SUPERADMIN`), RBAC middleware, log list + detail modal | Done |

---

## Open Questions

| # | Question | Decision |
|---|----------|----------|
| 1 | Log read operations (GET list)? | **Resolved** — `GET /logs` and `GET /logs/:id` for `SUPERADMIN` only |
| 2 | Hard delete vs soft delete? | **Resolved** — soft delete via `status = DELETED` |
| 3 | Optional password on user edit? | Yes — omit to keep existing password |
| 4 | Separate admin role? | **Resolved** — `ADMIN` (user management) and `SUPERADMIN` (+ audit logs, role promotion) |
| 5 | Reuse email after soft delete? | No for assessment — unique index on `email` retained |
| 6 | Demote superadmin to admin? | **No** — promotion only; `ADMIN` → `SUPERADMIN` allowed, `SUPERADMIN` → `ADMIN` forbidden |
| 7 | Bootstrap seed role? | `SEED_ADMIN_ROLE=SUPERADMIN` default so logs are accessible on first login |

---
