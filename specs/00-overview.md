# 00 — Architecture & Overview (Laravel Go)

## Goal
Build **Notecraft**, a multi-user, Notion-like note-taking web application with an authenticated **Model Context Protocol (MCP)** server, built on **Laravel for Go (`go.laravel.com v0.2.0`)**.

## Tech Stack
- **Framework**: Laravel for Go (`go.laravel.com v0.2.0`, Go 1.27, `net/http`)
- **Frontend**: Inertia.js v3 + React 19 + TypeScript + Tailwind CSS v4 + Vite Plus (`vp build`)
- **Database**: PostgreSQL 17 (`go.laravel.com/db/postgres`, `go.laravel.com/schema`, `go.laravel.com/model`, `go.laravel.com/query`)
- **MCP Integration**: Built-in Streamable HTTP MCP JSON-RPC 2.0 server mounted at `/api/mcp` with SHA-256 Bearer integration token authentication, granular scopes, workspace RBAC, and audit logging.
- **Containerization**: Multi-stage optimized `Dockerfile` (Node 22 Vite Plus asset build + Go 1.27 static binary + minimal Alpine runtime) + `compose.yaml` (app + PostgreSQL 17).

## Organized Folder Structure
```text
note-taking/
├── specs/                        # Spec-Driven Development (SDD) source of truth
│   ├── 00-overview.md
│   ├── 01-database-schema.md
│   ├── 02-auth-and-security.md
│   ├── 03-handlers-and-routes.md
│   ├── 04-mcp-server.md
│   ├── 05-frontend-inertia.md
│   └── 06-docker-compose.md
├── bootstrap/                    # Laravel Go app wiring, middleware, Inertia shared props
├── database/
│   ├── migrations/               # Forward-only PostgreSQL migrations
│   ├── factories/                # Model factories for testing
│   └── seeders/                  # Database seeders
├── models/                       # Eloquent-style Go models + authorization helpers
├── services/                     # Application services (workspace bootstrap, token generation)
├── handlers/
│   ├── auth/                     # Register, Login (rate-limited), Logout
│   ├── account/                  # Profile & password management
│   ├── workspaces/               # Workspace CRUD & member management
│   ├── pages/                    # Notion-like page show, CRUD, archive, search
│   ├── blocks/                   # Transactional bulk block sync
│   ├── integrations/             # MCP integration tokens UI & audit logs
│   └── mcp/                      # Streamable HTTP MCP JSON-RPC 2.0 server & tools
├── routes/                       # web.go & api.go
├── resources/
│   ├── css/app.css               # Tailwind CSS v4 + Notion-like styles
│   ├── views/app.html            # Root Inertia template
│   └── js/
│       ├── app.tsx               # Inertia entry
│       ├── types/                # Shared TypeScript interfaces
│       ├── components/           # AppShell, Sidebar, BlockEditor, SlashMenu, QuickSearch
│       └── pages/                # Login, Register, WorkspacePage, WorkspaceSettings, AccountSettings, Integrations
├── tests/feature/                # HTTP feature tests using tests.New(t)
├── Dockerfile                    # Multi-stage optimized production build
├── compose.yaml                  # App + PostgreSQL 17 with healthchecks
├── Makefile                      # Developer workflow shortcuts
└── main.go                       # Laravel Go entrypoint
```

## Runtime Ports
- Web + API + MCP: `SERVER_HOST=0.0.0.0`, `SERVER_PORT=8000` (exposed on host `${APP_PORT:-8000}`).
- Healthcheck: `GET /up` (built-in Laravel Go health route).
- MCP Endpoint: `POST /api/mcp` (stateless Bearer token auth, no CSRF cookie required).
