# Testing & Acceptance

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## Testing Strategy

### 1 Backend test pyramid

| Layer | Tool | Scope |
|-------|------|-------|
| Unit | `testing`, `testify/assert`, `testify/mock` | `auth`, `user`, `audit` services; `platform/util`; audit publisher |
| Handler | Gin `httptest` | `auth` login; `user` request binding |
| Integration | `testcontainers-go` or Docker | GORM user repo + Mongo audit repo |

### 2 Required backend test cases

**Auth**

- Valid login returns `{ code: "0000", data: { token, user } }`
- Invalid password returns `{ code: "1002" }` with HTTP 401
- `DELETED` user login returns `{ code: "1002" }` or `{ code: "1006" }`
- Missing JWT returns `{ code: "1003" }` with HTTP 401
- JWT includes `role` claim; `/auth/me` returns `role`

**User module (`internal/user`)**

- Create user hashes password via GORM; default `status = ACTIVE`, default `role = ADMIN`
- Duplicate email returns `{ code: "1005" }` with HTTP 409
- `name` rejected when empty, > 100 chars, or only whitespace after sanitize
- `email` rejected when invalid format or length outside 3–100
- `name` / `email` sanitized (trim, name collapse spaces, email lowercase) before persist
- Update modifies `updated_at`; rejects `DELETED` users
- Delete sets `status = DELETED` (soft delete); row remains in PostgreSQL
- List returns `ACTIVE` users only; optional `search` filters by name, email, or id
- Superadmin can promote `ADMIN` → `SUPERADMIN` via update
- `SUPERADMIN` → `ADMIN` downgrade rejected with `{ code: "1007" }`
- Admin cannot change roles; self-role-change returns `{ code: "1007" }`

**Audit module (`internal/audit`)**

- `Publish` enqueues without synchronous MongoDB call
- Worker persists document with correct `event` and `user_id`
- `GET /logs` returns paginated list for `SUPERADMIN`; `403` for `ADMIN`
- `GET /logs/:id` returns single document; `404` for unknown id
- Role change appears in `USER_UPDATED` log `data.changes.role`

### 3 Frontend tests (optional but recommended)

| Tool | Scope |
|------|-------|
| Vitest + React Testing Library | Login form, protected route redirect, role-based nav, log modal render |

### 4 Coverage target

```bash
cd api && go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

**Target:** ≥ 70% statement coverage on `internal/` packages.

---

## Acceptance Criteria Checklist

- [x] Admin can log in with seeded credentials via React login page
- [x] User list renders as Ant Design data table with required columns
- [x] User list supports server-side pagination (10/20/50/100) and search by name, email, or ID
- [x] Create, edit, and delete users work end-to-end (React → Gin → GORM)
- [x] Delete performs soft delete (`status = DELETED`); deleted users cannot log in
- [x] User list shows `status` column; default list excludes deleted users
- [x] A newly created user can log in to the admin panel
- [x] Each CRUD operation produces a document in MongoDB `user_logs`
- [x] Log writes occur asynchronously (Gin handler does not block on MongoDB)
- [x] Users stored in PostgreSQL via GORM; logs in MongoDB
- [x] Unit tests pass with coverage report
- [x] Seed data present for users and logs
- [x] README documents setup, env vars, and AI workflow usage
- [x] Full stack runs via `docker compose up`
- [x] No plaintext passwords in repository or logs
- [ ] Users have `role` (`ADMIN` / `SUPERADMIN`); default new user is `ADMIN`
- [ ] `ADMIN` can manage users; cannot access `/logs`
- [ ] `SUPERADMIN` can manage users and view audit log list + detail modal
- [ ] Only `SUPERADMIN` can promote `ADMIN` → `SUPERADMIN` (one-way; no downgrade to `ADMIN`)

---

