# React Admin UI

[← Technical Design Index](./TECHNICAL_DESIGN.md)

---

## React Admin UI

### 1 Recommended frontend stack

| Concern | Choice | Rationale |
|---------|--------|-----------|
| Build tool | Vite | Fast dev server, simple Docker multi-stage build |
| UI framework | React 18 | Assessment admin UI requirement |
| Component library | [Ant Design](https://ant.design/) | Built-in `Table`, `Form`, `Modal`, admin layout |
| Routing | React Router v6 | Login guard + protected routes |
| HTTP client | Axios or fetch wrapper | Attach JWT on every request |
| State | React Context or Zustand | Auth token + current user (including `role`) |

Alternative admin themes that also satisfy the requirement: [MUI](https://mui.com/), [Refine](https://refine.dev/), [react-admin](https://marmelab.com/react-admin/).

### 2 Pages & routes

| React route | Component | Auth | Purpose |
|-------------|-----------|------|---------|
| `/login` | `LoginPage` | Public | Email/password form |
| `/users` | `UserListPage` | `ADMIN`, `SUPERADMIN` | User data table with pagination |
| `/users/new` | `UserFormPage` | `ADMIN`, `SUPERADMIN` | Create user |
| `/users/:id/edit` | `UserFormPage` | `ADMIN`, `SUPERADMIN` | Edit user |
| `/logs` | `LogListPage` | `SUPERADMIN` only | Audit log table + detail modal |

Use a shared **Admin Layout** (sidebar, header, logout button) wrapping protected routes. Sidebar items are **role-aware**:

| Nav item | Visible to |
|----------|------------|
| Users | `ADMIN`, `SUPERADMIN` |
| Logs | `SUPERADMIN` only |

**Route guards:**

- `ProtectedRoute` — requires valid JWT (redirect to `/login`).
- `RoleRoute` (or equivalent) — requires `user.role` in allowed list; redirect to `/users` or show 403 message when unauthorized (e.g. `ADMIN` navigating to `/logs`).

### 3 User list (data table)

Ant Design `Table` columns:

| Column | Source field | Notes |
|--------|--------------|-------|
| ID | `id` | Truncated display (`abcd.....wxyz`); full UUID copyable via Ant Design `Typography.Text` |
| Name | `name` | — |
| Email | `email` | — |
| Role | `role` | Ant Design `Tag` — `ADMIN` (blue), `SUPERADMIN` (purple/gold) |
| Status | `status` | Ant Design `Tag` — green `ACTIVE`, red `DELETED` |
| Created at | `created_at` | Formatted with `dayjs` |
| Updated at | `updated_at` | Formatted with `dayjs` |
| Actions | — | Edit / Delete (hidden for `DELETED` rows) |

**Server-side pagination** (`UserListPage.tsx`):

- State: `page` (default 1), `pageSize` (default 20), `total`.
- Controlled pagination via `pagination.onChange` — required when `current` and `pageSize` are set.
- Page size options: **10, 20, 50, 100** (`showSizeChanger`).
- Fetches via `listUsers({ page, limit: pageSize, search })` on `[page, pageSize, appliedSearch]` change.
- Stale-response guard: `requestIdRef` ignores out-of-order API responses.
- Header shows total count (`X users total`); pagination footer shows `showTotal`.

**Search:**

- Single input: search by name, email, or ID (partial match).
- Separate `search` (input value) vs `appliedSearch` (sent to API) — applies on Search button or Enter, not on every keystroke.
- Reset clears both and returns to page 1.

**Other UX:**

- Loading spinner on table; error toast on fetch failure.
- Delete opens confirm modal; soft delete via API, then list refresh.
- Success/error toast notifications after CRUD on other pages.

### 4 Audit log list (`LogListPage`)

**Access:** `SUPERADMIN` only.

Ant Design `Table` columns:

| Column | Source field | Notes |
|--------|--------------|-------|
| ID | `id` | MongoDB ObjectId; truncated + copyable |
| Event | `event` | Tag color by event type |
| Actor | `user_id` | UUID of user who performed the action |
| Target | `data.target_email` or `data.target_user_id` | Affected user |
| Created at | `created_at` | Formatted with `dayjs` |
| Actions | — | **View** button opens detail modal |

**Server-side pagination:** same pattern as user list — `page`, `pageSize`, `pagination.onChange`, options 10/20/50/100.

**Filters:**

- Optional `event` dropdown: All / `USER_CREATED` / `USER_UPDATED` / `USER_DELETED`
- Optional `search` input: actor id, target user id, or target email

**Detail modal (`LogDetailModal`):**

- Opens on row **View** click or row click.
- Read-only Ant Design `Modal` or `Drawer` showing:
  - Log id, event, actor `user_id`, `created_at`
  - `data.target_user_id`, `data.target_email`
  - `data.changes` and/or `data.snapshot` as formatted JSON (`Typography.Paragraph` + monospace block, or `Descriptions` component)
- Fetches full record via `GET /logs/:id` when list row data is insufficient (optional; list payload may be enough).

### 5 API integration pattern

```typescript
// frontend/src/api/client.ts
axios.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

// Response unwrapping — see [API Contract §5](./API_CONTRACT.md#5-frontend-response-handling)
```

Protected route guard redirects to `/login` when token is missing, or when API returns code `1003`.

**User list API client** (`frontend/src/api/users.ts`):

```typescript
export async function listUsers(params: ListUsersParams = {}): Promise<UserListResponse> {
  const { data } = await apiClient.get<UserListResponse>('/users', {
    params: {
      page: params.page ?? 1,
      limit: params.limit ?? 20,
      ...(params.search ? { search: params.search } : {}),
    },
  });
  return data;
}
```

Response type (`frontend/src/types/index.ts`): `{ items, total, page, limit }`.

**Audit log API client** (`frontend/src/api/logs.ts`):

```typescript
export async function listLogs(params: ListLogsParams = {}): Promise<LogListResponse> {
  const { data } = await apiClient.get<LogListResponse>('/logs', { params: { ... } });
  return data;
}

export async function getLog(id: string): Promise<AuditLog> {
  const { data } = await apiClient.get<AuditLog>(`/logs/${id}`);
  return data;
}
```

**User type** (`frontend/src/types/index.ts`):

```typescript
export type UserRole = 'ADMIN' | 'SUPERADMIN';

export interface User {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  status: UserStatus;
  created_at: string;
  updated_at: string;
}
```

### 6 Form validation (Ant Design)

Mirror API rules on **Login**, **Create user**, and **Edit user** forms:

| Field | Ant Design `rules` | Notes |
|-------|-------------------|-------|
| `name` | `required`, `min: 1`, `max: 100` | `normalize`: trim + collapse spaces before submit |
| `email` | `required`, `type: 'email'`, `min: 3`, `max: 100` | `normalize`: trim + lowercase before submit |
| `password` | `required` (create), `min: 8` | Optional on edit |
| `role` | `Select` — promote only | **Edit only**, visible when `currentUser.role === 'SUPERADMIN'` and target user is `ADMIN`. Options: keep `Admin` or promote to `Super Admin`. **No downgrade** — if target is already `SUPERADMIN`, role field is hidden/read-only |

**Create user:** no role field — API always assigns `ADMIN`.

**Edit user (superadmin promoting admin):** the role selector appears **only** when the target user is `ADMIN`. Selecting `Super Admin` promotes on save. There is **no option** to change a `SUPERADMIN` back to `ADMIN`.

```typescript
{currentUser.role === 'SUPERADMIN' && editingUser.role === 'ADMIN' && (
  <Form.Item name="role" label="Role">
    <Select options={[
      { value: 'ADMIN', label: 'Admin' },
      { value: 'SUPERADMIN', label: 'Super Admin' },
    ]} />
  </Form.Item>
)}
```

Submit includes `role` only when superadmin changed it from `ADMIN` to `SUPERADMIN`.

```typescript
const nameRules = [
  { required: true, message: 'Name is required' },
  { min: 1, max: 100, message: 'Name must be between 1 and 100 characters' },
];

const emailRules = [
  { required: true, message: 'Email is required' },
  { type: 'email' as const, message: 'Enter a valid email address' },
  { min: 3, max: 100, message: 'Email must be between 3 and 100 characters' },
];

function normalizeName(value: string) {
  return value.trim().replace(/\s+/g, ' ');
}

function normalizeEmail(value: string) {
  return value.trim().toLowerCase();
}
```

Display API `1001` validation messages in form-level or field-level error toasts.

---

