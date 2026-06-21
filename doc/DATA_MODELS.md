# Data Models

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## Data Models

### 1 Users (PostgreSQL via GORM)

**Table:** `users`

| Column | Type | Constraints | Notes |
|--------|------|-------------|-------|
| `id` | UUID | PRIMARY KEY | Generated on create |
| `name` | VARCHAR(255) | NOT NULL | Display name |
| `email` | VARCHAR(255) | NOT NULL, UNIQUE | Login identifier |
| `password_hash` | VARCHAR(255) | NOT NULL | bcrypt hash; never store plaintext |
| `role` | VARCHAR(20) | NOT NULL, DEFAULT `'ADMIN'` | Enum: `ADMIN`, `SUPERADMIN` |
| `status` | VARCHAR(20) | NOT NULL, DEFAULT `'ACTIVE'` | Enum: `ACTIVE`, `DELETED` |
| `created_at` | TIMESTAMPTZ | NOT NULL | GORM auto timestamp |
| `updated_at` | TIMESTAMPTZ | NOT NULL | GORM auto timestamp |

**GORM model** (`internal/user/model.go`):

```go
type Status string

const (
    StatusActive  Status = "ACTIVE"
    StatusDeleted Status = "DELETED"
)

type Role string

const (
    RoleAdmin      Role = "ADMIN"
    RoleSuperAdmin Role = "SUPERADMIN"
)

type User struct {
    ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    Name         string    `gorm:"size:255;not null"`
    Email        string    `gorm:"size:255;not null;uniqueIndex"`
    PasswordHash string    `gorm:"size:255;not null;column:password_hash"`
    Role         Role      `gorm:"type:varchar(20);not null;default:ADMIN;index"`
    Status       Status    `gorm:"type:varchar(20);not null;default:ACTIVE;index"`
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

func (User) TableName() string { return "users" }
```

**Status and role rules:**

| Rule | Behavior |
|------|----------|
| Create | New users are created with `status = ACTIVE` and `role = ADMIN` |
| Seed bootstrap | `SEED_ADMIN_*` user seeded with `SEED_ADMIN_ROLE` (default `SUPERADMIN`) |
| Delete | Soft delete — sets `status = DELETED`; row is retained in PostgreSQL |
| Login | Only `ACTIVE` users may authenticate |
| List (default) | `GET /users` returns `ACTIVE` users only |
| List search | Optional `search` query param matches `name`, `email`, or `id` (partial) |
| Edit | Cannot update a user with `status = DELETED` (returns 404) |
| Role promotion | Only `SUPERADMIN` actor may promote `ADMIN` → `SUPERADMIN` via `PUT /users/:id` |
| Role downgrade | **Not allowed** — `SUPERADMIN` → `ADMIN` rejected with `1007`; promotion is one-way only |
| Re-create email | Unique index on `email` applies to all rows; deleted users block email reuse unless handled separately |

### 1.1 Input validation (`name`, `email`)

Applied on **POST `/users`**, **PUT `/users/:id`**, and **POST `/auth/login`** (email only). Validation runs on the API before GORM writes. The React form mirrors the same rules for early feedback.

| Field | Rules | Sanitize | Error message (example) |
|-------|-------|----------|-------------------------|
| `name` | Required; length **1–100** (Unicode runes, not bytes) | Trim leading/trailing whitespace; collapse internal runs of whitespace to a single space; strip ASCII control characters (`\x00`–`\x1F`, `\x7F`) | `name must be between 1 and 100 characters` |
| `email` | Required; length **3–100**; valid email format | Trim whitespace; lowercase for storage and uniqueness checks | `email must be a valid email address` / `email must be between 3 and 100 characters` |

**Email format:** RFC 5322–style check via `github.com/go-playground/validator/v10` tag `email` (or equivalent). Reject values without `@`, with multiple `@`, or with invalid local/domain parts.

**Sanitize pipeline (order matters):**

1. Reject non-string JSON types → `1001`
2. Trim outer whitespace
3. For `name` only: strip control chars; collapse repeated spaces
4. For `email` only: normalize to lowercase
5. Enforce min/max length and format
6. Reject empty `name` after sanitize → `name is required`

**Go request DTOs (sketch):**

```go
type CreateUserRequest struct {
    Name     string `json:"name"     binding:"required,min=1,max=100"`
    Email    string `json:"email"    binding:"required,min=3,max=100,email"`
    Password string `json:"password" binding:"required,min=8"`
}

type UpdateUserRequest struct {
    Name     string  `json:"name"     binding:"required,min=1,max=100"`
    Email    string  `json:"email"    binding:"required,min=3,max=100,email"`
    Password *string `json:"password" binding:"omitempty,min=8"`
    Role     *Role   `json:"role"     binding:"omitempty,oneof=ADMIN SUPERADMIN"` // promotion only: ADMIN→SUPERADMIN; no downgrade
}

type LoginRequest struct {
    Email    string `json:"email"    binding:"required,min=3,max=100,email"`
    Password string `json:"password" binding:"required"`
}
```

**Service-layer sanitize (after binding, before persist):**

```go
func SanitizeName(s string) string {
    s = strings.TrimSpace(s)
    s = strings.Map(func(r rune) rune {
        if r < 32 || r == 127 { return -1 }
        return r
    }, s)
    return strings.Join(strings.Fields(s), " ")
}

func SanitizeEmail(s string) string {
    return strings.ToLower(strings.TrimSpace(s))
}
```

**Validation failure response (`400`):**

```json
{ "code": "1001", "message": "name must be between 1 and 100 characters" }
```

**Schema management:** GORM `AutoMigrate(&User{})` on startup (assessment scope). Optional upgrade: `golang-migrate` SQL files for production.

**JSON response DTO** (password never exposed; `internal/user/model.go`):

```go
type Response struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    Role      Role      `json:"role"`
    Status    Status    `json:"status"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### 2 UserLogs (MongoDB — `internal/audit`)

**Collection:** `user_logs`

| Field | Type | Description |
|-------|------|-------------|
| `_id` | ObjectId | MongoDB document ID |
| `user_id` | string | Actor who performed the action (JWT subject) |
| `event` | string | `USER_CREATED`, `USER_UPDATED`, `USER_DELETED` |
| `data` | object | Event payload — target user ID, before/after snapshot |
| `created_at` | ISODate | Timestamp of log entry |

**Example document:**

```json
{
  "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "event": "USER_UPDATED",
  "data": {
    "target_user_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
    "changes": {
      "name": { "from": "Alice", "to": "Alice Smith" }
    }
  },
  "created_at": "2026-06-19T10:30:00Z"
}
```

**Indexes** (created on startup):

- `{ created_at: -1 }`
- `{ user_id: 1, created_at: -1 }`
- `{ "data.target_user_id": 1 }`

---

