# Audit Logging

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## Audit Logging

### 1 Events

| Event constant | Trigger |
|----------------|---------|
| `USER_CREATED` | Successful GORM create (`status = ACTIVE`, default `role = ADMIN`) |
| `USER_UPDATED` | Successful GORM update on an `ACTIVE` user (name, email, password, or role) |
| `USER_DELETED` | Successful soft delete (`status` set to `DELETED`) |
| `USER_ROLE_UPDATED` | Emitted as part of `USER_UPDATED` when `role` changes (`changes.role.from` / `changes.role.to`) |

Each event is emitted **after** the PostgreSQL transaction commits.

### 2 Async pipeline

**Pattern:** in-process producer–consumer with a buffered Go channel (`internal/audit/publisher.go`).

**Publisher initialization** (in `internal/app/app.go`):

```go
auditMod, err := audit.NewModule(mongoDB, cfg)  // repo + ChannelPublisher workers
defer auditMod.Close(5 * time.Second)
userMod := user.NewModule(db, auditMod.Publisher)
```

Config: `LOG_CHANNEL_BUFFER` (default 1024), `LOG_WORKER_COUNT` (default 2).

```
user.Service.Create()
    → GORM db.Create(&user)     [sync, PostgreSQL; status = ACTIVE, role = ADMIN]
    → audit.Publisher.Publish(event)
    → return HTTP 201

user.Service.Update()  [role promotion ADMIN → SUPERADMIN by superadmin]
    → GORM db.Save(&user)
    → audit.Publisher.Publish(USER_UPDATED with role in changes)
    → return HTTP 200

user.Service.Delete()
    → GORM soft delete (status = DELETED)
    → audit.Publisher.Publish(USER_DELETED)
    → return HTTP 200

Background audit.ChannelPublisher workers (goroutines):
    for event := range logChannel {
        audit.Repository.Insert(ctx, logEntry)
    }
```

**Why this satisfies “asynchronous communication style”:**

- The Gin handler does not await MongoDB I/O.
- Logging uses message-passing (channel) between producer and consumer goroutines.

### 3 Failure handling

| Scenario | Behavior |
|----------|----------|
| Channel full | Bounded buffer (≥ 1000); brief block on publish |
| MongoDB write fails | Retry up to 3 times with exponential backoff |
| Graceful shutdown | Drain channel with timeout before server exit |

### 4 `data` payload schema (`internal/audit/model.go`)

```go
type LogData struct {
    TargetUserID string                 `bson:"target_user_id,omitempty" json:"target_user_id,omitempty"`
    TargetEmail  string                 `bson:"target_email,omitempty" json:"target_email,omitempty"`
    Changes      map[string]interface{} `bson:"changes,omitempty" json:"changes,omitempty"`
    Snapshot     map[string]interface{} `bson:"snapshot,omitempty" json:"snapshot,omitempty"`
}
```

- **CREATE:** `snapshot` with name, email, `status: ACTIVE`, `role: ADMIN` (no password).
- **UPDATE:** `changes` with field-level from/to (including `role` when promoted).
- **DELETE:** `changes` with `{ "status": { "from": "ACTIVE", "to": "DELETED" } }` plus snapshot of name/email/role.

### 5 Log read API (superadmin only)

Read endpoints live in the **`audit`** module. They query MongoDB directly (not the async channel).

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/logs` | JWT + `SUPERADMIN` | Paginated log list |
| GET | `/logs/:id` | JWT + `SUPERADMIN` | Single log by MongoDB ObjectId |

**Query params on `GET /logs`:**

| Param | Default | Description |
|-------|---------|-------------|
| `page` | `1` | 1-based page number |
| `limit` | `20` | Page size |
| `event` | (empty) | Optional filter: `USER_CREATED`, `USER_UPDATED`, `USER_DELETED` |
| `search` | (empty) | Optional; matches actor `user_id`, `data.target_user_id`, or `data.target_email` (partial) |

**List response `data` shape:**

```json
{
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
  "total": 42,
  "page": 1,
  "limit": 20
}
```

**Detail response `data`:** same object shape as a single list item.

**Errors:**

| Code | When |
|------|------|
| `1003` | Missing or invalid JWT |
| `1007` | Authenticated `ADMIN` attempts log endpoints |
| `1004` | Log id not found |
| `1001` | Invalid log id format |

---
