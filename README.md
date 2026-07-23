# SFserver — Lightweight Go API Template

Simple, fast and production-ready backend starter built with clean architecture.  
Designed to be cloned, customized and deployed as a foundation for your next Go project.

## Stack

- **Go** (Gin framework)
- **PostgreSQL** (pgx)
- **Redis**
- **Docker Compose** for local infra
- **Makefile** for dev workflow

## Quick Start

```bash
# 1. Run wia 1 command 
make docker-up

# 2. OR just spin up DB + Redis
make docker-db

# And run server locally (hot reload friendly)
go run ./cmd/api

# 3. Test it
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"username":"toshka","password":"securepass123","email":"t@gentoo.org"}'
```

## Project structure

```
cmd/api/          # Entry point
internal/
├── database/     # Postgres + Redis connections
├── handler/      # HTTP layer (Gin)
├── models/       # Request/Response structs & validation tags
├── repository/   # DB queries
└── service/      # Business logic + cache
```

## API Endpoints

| Method | Endpoint       | Description                           |
| :----- | :------------- | :------------------------------------ |
| POST   | `/users`       | Create new user (hashes password)     |
| GET    | `/users/:id`   | Get user by ID (cached via Redis)     |
| PUT    | `/users/:id`   | Update user password                  |
| DELETE | `/users/:id`   | Delete user (requires password check) |

> **Note:** All endpoints return JSON. Errors use standard HTTP status codes.

## Key Features

```
- Full CRUD with bcrypt password hashing
- Redis Cache-Aside for GET /users/:id (abt 7x boost)
- Graceful shutdown (no dropped requests on Ctrl+C)
- Clean 3-layer arch (Handler → Service → Repo)
- BLAZING
- cool
```

PRs welcome. Issues too if u spot bugs
