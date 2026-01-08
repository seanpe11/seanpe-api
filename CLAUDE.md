# SeanPe API Server - Project Context

## Project Overview
Building a general-purpose Go API server for Sean's personal k3s cluster homelab. This is Sean's first Go project, coming from a TypeScript/Node.js background. The API server will handle multiple services including quotes collection, PKMS (Personal Knowledge Management System), and service health monitoring.

## Technical Stack
- **Language**: Go 1.22+
- **Framework**: Gin (similar to Express.js)
- **Database**: PostgreSQL (via CNPG cluster in k3s or Supabase for dev)
- **SQL Management**: sqlc (SQL as source of truth, generates type-safe Go code)
- **Documentation**: Swag (auto-generates OpenAPI/Swagger docs)
- **Container**: Docker for k3s deployment
- **Infrastructure**: k3s cluster with Cloudflare Tunnels

## Current Project Structure
```
seanpe-api/
├── cmd/server/main.go         # Main entry point
├── internal/
│   ├── api/                   # HTTP handlers and routers
│   │   ├── pkms_router.go     # PKMS routes
│   │   ├── health_monitor.go  # Health check endpoints
│   │   └── middleware.go      # CORS, auth middleware
│   ├── config/                # Configuration management
│   │   └── config.go
│   └── db/                    # sqlc generated code (DO NOT EDIT)
├── sql/
│   ├── schema/                # Database schemas (source of truth)
│   │   └── 001_pkms_tables.sql
│   └── queries/               # SQL queries for sqlc
│       └── pkms_notes.sql
├── docs/                      # Auto-generated Swagger docs
├── k8s/                       # Kubernetes manifests
├── .env                       # Local development config
├── sqlc.yaml                  # sqlc configuration
├── go.mod                     # Go dependencies
└── Dockerfile                 # Container build
```

## Database Conventions
- **Table Prefix**: All tables use `spa_` prefix (seanpe-api), followed by router name for the table (e.g., `spa_pkms_quotes`, `spa_pkms_habit_tracking`, `spa_algo-betting_bet_history`)
- **Migrations**: SQL files in `sql/schema/` are the source of truth

## Development Environment Setup

### Local PostgreSQL Connection (CNPG)
```bash
# Find CNPG cluster
kubectl get clusters.postgresql.cnpg.io -A

# Port forward for local development
kubectl port-forward -n default svc/[cluster-name]-rw 5432:5432

# Get app user password
kubectl get secret -n default [cluster-name]-app -o jsonpath='{.data.password}' | base64 -d
```

### Environment Variables (.env)
```bash
DATABASE_URL=postgres://app:password@localhost:5432/app?sslmode=disable
PORT=8080
ENVIRONMENT=development
```

### Production Database URL (when deployed in k3s)
```bash
DATABASE_URL=postgres://app:password@[cluster-name]-rw.default.svc.cluster.local:5432/app?sslmode=require
```

## Key Development Workflows

### Adding New Features
1. **Define Schema**: Create/update SQL in `sql/schema/`
2. **Write Queries**: Add queries in `sql/queries/`
3. **Generate Code**: Run `sqlc generate`
4. **Create Handler**: Add router/handler in `internal/api/`
5. **Update Routes**: Wire up in `cmd/server/main.go`
6. **Generate Docs**: Run `swag init -g cmd/server/main.go -o docs`

### Common Commands
```bash
# Generate sqlc code from SQL
sqlc generate

# Generate Swagger documentation
swag init -g cmd/server/main.go -o docs

# Run locally
go run cmd/server/main.go

# Build binary
go build -o bin/seanpe-api cmd/server/main.go

# Build Docker image
docker build -t seanpe-api:latest .

# Run tests
go test ./...
```

## Current Implementation Status

### Completed
- [x] Basic project structure
- [x] Gin router setup with Express-like pattern
- [x] Environment configuration

### In Progress
- [ ] PostgreSQL connection setup
- [ ] sqlc configuration
- [ ] PKMS router scaffold
- [ ] Health monitoring endpoints
- [ ] PKMS CRUD operations with sqlc
- [ ] Authentication middleware (API keys)
- [ ] Quotes management system
- [ ] Swagger documentation integration

### TODO
- [ ] Complete PKMS implementation
- [ ] Add quotes router with `spa_` prefixed tables
- [ ] Implement API key authentication
- [ ] Create Dockerfile for k3s deployment
- [ ] Write k8s manifests (Deployment, Service, Ingress)
- [ ] Set up CI/CD pipeline
- [ ] Add rate limiting middleware
- [ ] Implement request/response logging
- [ ] Add metrics endpoint for Prometheus

## Design Patterns & Conventions

### Go/Gin Patterns (Coming from Express.js)
- **Routers**: Similar to Express - use route groups and handlers
- **Middleware**: Chain functions that process requests
- **Context**: `gin.Context` combines req/res from Express
- **JSON**: Use `c.JSON()` instead of `res.json()`
- **Params**: `c.Param("id")` instead of `req.params.id`
- **Query**: `c.Query("limit")` instead of `req.query.limit`
- **Body**: `c.ShouldBindJSON(&struct)` instead of `req.body`

### File Naming
- Go files: `snake_case.go`
- Exported functions/types: `CamelCase`
- Package names: lowercase, short

### SQL with sqlc
- SQL files are the source of truth
- Schema files go in `sql/schema/`, query files go in `sql/queries/`
- Never edit generated code in `internal/db/`
- Query comments like `-- name: GetNote :one` define function names
- `:one` returns single row, `:many` returns slice, `:exec` returns nothing

## Learning Resources & Notes

### Sean's Background
- Experienced with TypeScript, Node.js, Express
- Familiar with Kubernetes, running k3s homelab
- Has Cloudflare Tunnels setup
- Uses Supabase for dev, CNPG cluster for production
- Prefers reading and understanding code before implementing

### Key Learning Points
1. **sqlc workflow**: Write SQL → Generate Go → Use in handlers
2. **Gin routing**: Similar to Express but with groups
3. **Go error handling**: Always check `if err != nil`
4. **Database connections**: Use connection pools, not single connections
5. **Context**: Pass `context.Context` for cancellation/timeouts

## Project Goals
1. Learn Go, Gin, and sqlc through practical implementation
2. Create a production-ready API server for k3s cluster
3. Build multiple services (quotes, PKMS, monitoring) in one API
4. Maintain clean separation with table prefixes and schemas
5. Generate documentation automatically with Swag

## Current Questions/Blockers
- Deciding between CNPG cluster vs Supabase for development
- Best practices for multi-service API in single server
- Authentication strategy (API keys vs JWT)

## Important Context
- Repository name: `seanpe-api`
- Table prefix convention: `spa_` (seanpe-api)
- Running in k3s cluster as part of homelab
- Needs to integrate with existing Cloudflare Tunnel setup
- Should be extensible for future services

---
*This document provides context for Claude Code to continue development of the SeanPe API server project.*
