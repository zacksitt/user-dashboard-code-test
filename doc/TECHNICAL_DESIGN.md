# Managing User Records App — Technical Design

**Project:** Senior Software Engineer Assessment  
**Document version:** 1.7  
**Last updated:** 2026-06-19  
**Status:** Implemented

---

## 1. Executive Summary

This document defines the technical approach for the **Managing User Records App**: a full-stack user management system with a **Go + Gin** REST API, **GORM + PostgreSQL** for user persistence, **MongoDB** for audit logs, and a **React** admin UI. CRUD operations are exposed as JSON endpoints; the React frontend renders a data-table admin panel with role-based access. **Superadmin** users can browse audit logs; **admin** users manage users only. An asynchronous logging pipeline decouples MongoDB writes from the HTTP request lifecycle. The Go backend uses a **modular (feature-based)** layout: `auth`, `user`, and `audit` modules composed by `internal/app`.

### Confirmed technology stack

| Layer | Technology |
|-------|------------|
| Backend language | Go 1.22+ |
| HTTP framework | [Gin](https://gin-gonic.com/) |
| ORM | [GORM](https://gorm.io/) |
| Relational DB | PostgreSQL 16 |
| NoSQL DB | MongoDB 7 |
| Frontend | React 18+ (Admin UI) |
| Infrastructure | Docker Compose |

---

## 2. Scope

### 2.1 In scope

| Capability | Description |
|------------|-------------|
| Admin login | Authenticate with email and password |
| User CRUD | Create, list, edit, and delete users via React admin panel |
| User login | Any user created through the admin panel can log into the same admin panel |
| User list | Data-table presentation with pagination, search, role column, and standard columns |
| Audit log viewer | Paginated log list + detail modal (superadmin only) |
| Role-based access | `ADMIN` and `SUPERADMIN`; promotion one-way only (`ADMIN` → `SUPERADMIN`) |
| Audit logging | Record every user CRUD action (including role changes) |
| Async logging | Decouple log persistence from HTTP request lifecycle |
| Dual storage | PostgreSQL (users via GORM); MongoDB (logs) |
| Unit tests | Coverage across backend modules (`auth`, `user`, `audit`, `platform`) |
| Sample data | Pre-seeded users and user logs; optional bulk seed (~1000 users) |
| AI workflows | Document tools and processes used during development |

### 2.2 Out of scope

- Fine-grained permissions beyond `ADMIN` / `SUPERADMIN` (e.g. read-only viewer)
- Password reset / email verification
- Multi-tenant or organization isolation
- Production-grade observability beyond structured application logs
- CI/CD pipeline (optional enhancement)

---

## 3. Requirements Traceability

| Req # | Requirement | Design doc | Verification |
|-------|-------------|------------|--------------|
| R1 | Admin login (email, password) | [Authentication](./AUTHENTICATION.md) | API + React login test |
| R2 | User list in data-table format | [Frontend](./FRONTEND.md) | UI with pagination, search, role column |
| R10 | Audit log list and detail view | [Frontend](./FRONTEND.md), [API Contract](./API_CONTRACT.md) | Superadmin log table + detail modal |
| R11 | Role-based access control | [Authentication](./AUTHENTICATION.md) | Admin vs superadmin API/UI enforcement |
| R3 | CRUD logging for every user action | [Audit Logging](./AUDIT_LOGGING.md) | Assert MongoDB document after each operation |
| R4 | Async logging communication | [Audit Logging](./AUDIT_LOGGING.md) §2 | Unit test: handler returns before log write completes |
| R5 | Admin UI template/theme | [Frontend](./FRONTEND.md) | Themed layout in browser |
| R6 | RDBMS for users | [Data Models](./DATA_MODELS.md) §1, [Infrastructure](./INFRASTRUCTURE.md) §1 | PostgreSQL + GORM AutoMigrate |
| R7 | NoSQL for logs | [Data Models](./DATA_MODELS.md) §2, [Infrastructure](./INFRASTRUCTURE.md) §1 | MongoDB collection with sample documents |
| R8 | Unit test coverage | [Testing](./TESTING.md) | `go test ./...` with coverage report |
| R9 | AI-powered services | [AI Workflow](./AI_WORKFLOW.md) §1 | README section + this document set |
| D1 | Completed users data | [Infrastructure](./INFRASTRUCTURE.md) §3 | Seed script output |
| D2 | Completed user logs data | [Infrastructure](./INFRASTRUCTURE.md) §3 | Seed script output |

---

## 4. Document Map

| Document | Contents |
|----------|----------|
| [ARCHITECTURE.md](./ARCHITECTURE.md) | High-level diagram, modular backend layout, dependency rules, project directory tree |
| [DATA_MODELS.md](./DATA_MODELS.md) | PostgreSQL `users` schema, MongoDB `user_logs`, validation rules |
| [AUTHENTICATION.md](./AUTHENTICATION.md) | JWT strategy, login flow, authorization model |
| [API_CONTRACT.md](./API_CONTRACT.md) | REST endpoints, response envelope, error codes, route registration |
| [FRONTEND.md](./FRONTEND.md) | React pages, Ant Design table/forms, API integration |
| [AUDIT_LOGGING.md](./AUDIT_LOGGING.md) | Event types, async channel pipeline, failure handling |
| [INFRASTRUCTURE.md](./INFRASTRUCTURE.md) | Tech stack, env vars, Docker Compose, seeding, security, local dev |
| [TESTING.md](./TESTING.md) | Test pyramid, required test cases, acceptance checklist |
| [AI_WORKFLOW.md](./AI_WORKFLOW.md) | AI workflows, implementation phases, open questions |

---

## 5. References

- Assessment brief: [`doc/req.txt`](./req.txt)
- Gin: [https://gin-gonic.com/docs/](https://gin-gonic.com/docs/)
- GORM: [https://gorm.io/docs/](https://gorm.io/docs/)
- PostgreSQL GORM driver: [https://gorm.io/docs/connecting_to_the_database.html#PostgreSQL](https://gorm.io/docs/connecting_to_the_database.html#PostgreSQL)
- MongoDB Go driver: [https://www.mongodb.com/docs/drivers/go/current/](https://www.mongodb.com/docs/drivers/go/current/)
- Ant Design: [https://ant.design/components/overview/](https://ant.design/components/overview/)
- JWT Go: [https://github.com/golang-jwt/jwt](https://github.com/golang-jwt/jwt)
- Vite: [https://vitejs.dev/](https://vitejs.dev/)
