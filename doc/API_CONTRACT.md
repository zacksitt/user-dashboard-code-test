# REST API Contract

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## REST API Contract

Base path: `/api/v1`

All endpoints return a **uniform JSON envelope**. Business outcome is determined by the `code` field; `"0000"` always means success.

### 1 Response envelope

**Success:**

```json
{
  "code": "0000",
  "message": "success",
  "data": {}
}
```

**Error:**

```json
{
  "code": "1001",
  "message": "email is required"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `code` | string | Yes | `"0000"` = success; any other value = error |
| `message` | string | Yes | Human-readable status or error description |
| `data` | object \| array \| null | No | Present on success; omitted or `null` on error |

**Go response helpers** (`internal/platform/apiresponse/response.go`):

```go
type APIResponse struct {
    Code    string      `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
    c.JSON(http.StatusOK, APIResponse{Code: "0000", Message: "success", Data: data})
}

func Error(c *gin.Context, httpStatus int, code, message string) {
    c.JSON(httpStatus, APIResponse{Code: code, Message: message})
}
```

### 2 Response codes

| Code | Message (default) | HTTP status | When |
|------|-------------------|-------------|------|
| `0000` | `success` | 200 / 201 | Operation succeeded |
| `1001` | `validation failed` | 400 | Request body or query param invalid |
| `1002` | `invalid credentials` | 401 | Wrong email or password |
| `1003` | `unauthorized` | 401 | Missing, expired, or invalid JWT |
| `1004` | `user not found` | 404 | User ID does not exist |
| `1005` | `email already exists` | 409 | Duplicate email on create/update |
| `1006` | `user is deleted` | 404 | Operation on a `DELETED` user |
| `1007` | `forbidden` | 403 | Authenticated but not permitted (wrong role or invalid role change) |
| `9999` | `internal server error` | 500 | Unhandled server error |

> **Convention:** `"0000"` is the only success code. All other codes indicate failure. The React client should check `response.data.code === "0000"` before reading `data`.

### 3 Auth endpoints

| Method | Path | Auth | Request body |
|--------|------|------|--------------|
| POST | `/auth/login` | No | `{ "email", "password" }` |
| GET | `/auth/me` | Yes | — |

**POST `/auth/login` — success (`200`):**

```json
{
  "code": "0000",
  "message": "success",
  "data": {
    "token": "eyJhbG...",
    "user": {
      "id": "uuid",
      "name": "Admin",
      "email": "admin@example.com",
      "role": "SUPERADMIN",
      "status": "ACTIVE",
      "created_at": "2026-06-19T10:00:00Z",
      "updated_at": "2026-06-19T10:00:00Z"
    }
  }
}
```

**POST `/auth/login` — invalid credentials (`401`):**

```json
{
  "code": "1002",
  "message": "invalid credentials"
}
```

**GET `/auth/me` — success (`200`):**

```json
{
  "code": "0000",
  "message": "success",
  "data": {
    "id": "uuid",
    "name": "Admin",
    "email": "admin@example.com",
    "role": "SUPERADMIN",
    "status": "ACTIVE",
    "created_at": "2026-06-19T10:00:00Z",
    "updated_at": "2026-06-19T10:00:00Z"
  }
}
```

### 4 User endpoints

Requires JWT + role `ADMIN` or `SUPERADMIN`.

| Method | Path | Auth | Request / query |
|--------|------|------|-----------------|
| GET | `/users` | Yes | `?page=1&limit=20&search=...` |
| GET | `/users/:id` | Yes | — |
| POST | `/users` | Yes | `{ "name", "email", "password" }` — always creates `role = ADMIN` |
| PUT | `/users/:id` | Yes | `{ "name", "email", "password?", "role?" }` |
| DELETE | `/users/:id` | Yes | — |

**Query params on `GET /users`:**

| Param | Default | Description |
|-------|---------|-------------|
| `page` | `1` | 1-based page number; clamped to ≥ 1 in service |
| `limit` | `20` | Page size; clamped to ≥ 1 in service |
| `search` | (empty) | Optional; trimmed. Matches `name`, `email`, or `id` (partial). |

**List behavior:**

- Always returns **`ACTIVE` users only** — deleted users are excluded (no `status` query param).
- If `search` is a valid UUID → exact `id` match OR partial `name` / `email` match (`ILIKE`).
- Otherwise → partial match on `name`, `email`, or `id::text` (prefix match on ID text).
- LIKE wildcards in `search` are escaped; results ordered by `created_at DESC`.

**Role update rules on `PUT /users/:id` (promotion only — no downgrade):**

Only **`ADMIN` → `SUPERADMIN`** is permitted. **`SUPERADMIN` → `ADMIN`** is never allowed.

| Actor role | `role` in body | Target current role | Result |
|------------|----------------|---------------------|--------|
| `ADMIN` | omitted | any | Allowed — other fields updated |
| `ADMIN` | any value | any | `403` / `1007` forbidden |
| `SUPERADMIN` | omitted | any | Allowed — other fields updated |
| `SUPERADMIN` | `SUPERADMIN` | `ADMIN` | Allowed — **promotes** user |
| `SUPERADMIN` | `ADMIN` | `SUPERADMIN` | `403` / `1007` — **downgrade not allowed** |
| `SUPERADMIN` | `SUPERADMIN` | `SUPERADMIN` | Allowed — no-op (already superadmin) |
| `SUPERADMIN` | change own role | self | `403` / `1007` — self-change not allowed |

**GET `/users` — success (`200`):**

```json
{
  "code": "0000",
  "message": "success",
  "data": {
    "items": [
      {
        "id": "uuid",
        "name": "Alice",
        "email": "alice@example.com",
        "role": "ADMIN",
        "status": "ACTIVE",
        "created_at": "2026-06-19T10:00:00Z",
        "updated_at": "2026-06-19T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "limit": 20
  }
}
```

**POST `/users` — success (`201`):**

```json
{
  "code": "0000",
  "message": "success",
  "data": {
    "id": "uuid",
    "name": "Bob",
    "email": "bob@example.com",
    "role": "ADMIN",
    "status": "ACTIVE",
    "created_at": "2026-06-19T10:00:00Z",
    "updated_at": "2026-06-19T10:00:00Z"
  }
}
```

**PUT `/users/:id` — success (`200`):** same `data` shape as single user above.

**DELETE `/users/:id` — success (`200`):**

```json
{
  "code": "0000",
  "message": "success",
  "data": null
}
```

**Error examples:**

```json
{ "code": "1005", "message": "email already exists" }
{ "code": "1004", "message": "user not found" }
{ "code": "1006", "message": "user is deleted" }
{ "code": "1001", "message": "name is required" }
{ "code": "1001", "message": "name must be between 1 and 100 characters" }
{ "code": "1001", "message": "email must be a valid email address" }
{ "code": "1001", "message": "email must be between 3 and 100 characters" }
{ "code": "1007", "message": "forbidden" }
```

### 5 Audit log endpoints

Requires JWT + role `SUPERADMIN` only. See [Audit Logging §5](./AUDIT_LOGGING.md#5-log-read-api-superadmin-only) for full query/filter details.

| Method | Path | Auth | Request / query |
|--------|------|------|-----------------|
| GET | `/logs` | Yes | `?page=1&limit=20&event=...&search=...` |
| GET | `/logs/:id` | Yes | MongoDB ObjectId |

**GET `/logs` — success (`200`):**

```json
{
  "code": "0000",
  "message": "success",
  "data": {
    "items": [
      {
        "id": "665a1b2c3d4e5f6789012345",
        "user_id": "actor-uuid",
        "event": "USER_UPDATED",
        "data": {
          "target_user_id": "target-uuid",
          "target_email": "alice@example.com",
          "changes": {
            "role": { "from": "ADMIN", "to": "SUPERADMIN" }
          }
        },
        "created_at": "2026-06-19T10:30:00Z"
      }
    ],
    "total": 10,
    "page": 1,
    "limit": 20
  }
}
```

**GET `/logs/:id` — success (`200`):** single log object (same shape as list item).

**GET `/logs/:id` — not found (`404`):**

```json
{ "code": "1004", "message": "log not found" }
```

### 6 Frontend response handling

```typescript
// frontend/src/api/client.ts
axios.interceptors.response.use((response) => {
  const { code, message, data } = response.data;
  if (code !== '0000') {
    return Promise.reject(new Error(message || 'Request failed'));
  }
  response.data = data; // unwrap envelope for callers
  return response;
});
```

On `1003` (unauthorized), clear token and redirect to `/login`. On `1007` (forbidden), show error toast; do not redirect.

### 7 Route registration (modular)

Routes are registered per module; `internal/app` composes the router:

```go
// cmd/server/main.go — thin entrypoint
cfg, _ := config.Load()
application, _ := app.New(cfg)
application.Run()

// internal/app/app.go — wiring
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

Each module owns its route group:

```go
// internal/auth/routes.go
func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, jwtAuth gin.HandlerFunc) {
    auth := v1.Group("/auth")
    auth.POST("/login", h.Login)
    v1.GET("/auth/me", jwtAuth, h.Me)
}

// internal/user/routes.go
func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, jwtAuth, requireAdmin gin.HandlerFunc) {
    users := v1.Group("/users")
    users.Use(jwtAuth, requireAdmin)
    users.GET("", h.List)
    users.GET("/:id", h.Get)
    users.POST("", h.Create)
    users.PUT("/:id", h.Update)
    users.DELETE("/:id", h.Delete)
}

// internal/audit/routes.go
func RegisterRoutes(v1 *gin.RouterGroup, h *Handler, jwtAuth, requireSuperAdmin gin.HandlerFunc) {
    logs := v1.Group("/logs")
    logs.Use(jwtAuth, requireSuperAdmin)
    logs.GET("", h.List)
    logs.GET("/:id", h.Get)
}
```

---

