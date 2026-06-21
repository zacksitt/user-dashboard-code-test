# Authentication

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## Authentication

### 1 Strategy

| Concern | Choice |
|---------|--------|
| Password hashing | bcrypt (cost 12) via `golang.org/x/crypto/bcrypt` |
| Token format | JWT (HS256) via `github.com/golang-jwt/jwt/v5` |
| Token transport | `Authorization: Bearer <token>` header from React |
| Token storage (client) | `localStorage` or `sessionStorage` (assessment); httpOnly cookie optional upgrade |
| Gin middleware | `platform/middleware.JWTAuth()` validates JWT on protected routes |
| Authorization | `platform/middleware.RequireRole(...)` enforces role after JWT validation |

### 2 Default admin credentials

Seed one bootstrap admin via seed script. Credentials from environment variables:

```env
SEED_ADMIN_EMAIL=admin@example.com
SEED_ADMIN_PASSWORD=changeme
SEED_ADMIN_ROLE=SUPERADMIN
```

The bootstrap admin is seeded with role **`SUPERADMIN`** by default so audit logs and role promotion are available on first login. Override with `SEED_ADMIN_ROLE=ADMIN` only if a non-superadmin bootstrap is required (logs menu will be hidden for that account).

### 3 Login flow

```
1. React POST /api/v1/auth/login  { email, password }
2. auth.Handler → auth.Service → user.Reader.FindByEmail (status must be ACTIVE)
3. bcrypt.CompareHashAndPassword
4. Reject with 401 if user not found or status = DELETED
5. Issue JWT { sub: userID, email, role, exp }
6. Return { code: "0000", message: "success", data: { token, user } }
7. React stores token + user (including role); redirects to /users
8. Subsequent requests include Authorization header; client checks code === "0000"
```

### 4 Authorization model

Users have a **`role`** field: `ADMIN` or `SUPERADMIN`.

| Role | User management | Audit log viewer | Promote ADMIN → SUPERADMIN |
|------|-----------------|------------------|----------------------------|
| `ADMIN` | Yes — list, create, edit, delete users | No | No |
| `SUPERADMIN` | Yes — list, create, edit, delete users | Yes — list logs, open detail modal | Yes — on user update only |

**Default role:** new users created via `POST /users` receive `role = ADMIN`.

**Promotion only — no downgrade:**

Roles are **one-way**. A user may be promoted from `ADMIN` to `SUPERADMIN`, but **never** demoted from `SUPERADMIN` to `ADMIN`. Once promoted, the role is permanent for that account.

| Transition | Allowed? |
|------------|----------|
| `ADMIN` → `SUPERADMIN` | Yes — by a `SUPERADMIN` actor via `PUT /users/:id` |
| `SUPERADMIN` → `ADMIN` | **No** — rejected with `1007` |
| Any other role change | **No** |

**Role promotion rules (API enforced):**

| Rule | Behavior |
|------|----------|
| Who can promote | Only an authenticated `SUPERADMIN` actor |
| Allowed transition | `ADMIN` → `SUPERADMIN` only (promotion) |
| Downgrade | **Not allowed** — `SUPERADMIN` → `ADMIN` always rejected with `1007` |
| Demotion | Same as downgrade — not supported |
| Self-change | Actor cannot change their own role |
| Admin update | `ADMIN` actors must not send `role` in update body; ignored or rejected with `1007` |
| Create | `POST /users` does not accept `role`; all new users start as `ADMIN` |

**Route protection:**

| Route group | Middleware |
|-------------|------------|
| `/auth/login` | Public |
| `/auth/me` | `JWTAuth` |
| `/users/*` | `JWTAuth` + `RequireRole(ADMIN, SUPERADMIN)` |
| `/logs/*` | `JWTAuth` + `RequireRole(SUPERADMIN)` |

**JWT claims** (issued at login, validated on each request):

```json
{
  "sub": "user-uuid",
  "email": "admin@example.com",
  "role": "SUPERADMIN",
  "exp": 1710000000
}
```

The React app reads `user.role` from login/`/auth/me` to show or hide navigation (e.g. Logs sidebar item) and form fields (role selector on edit).

### 5 Logout

Client-side: remove token and user from storage and redirect to `/login`. Optional server-side token blocklist omitted for assessment scope.

---
