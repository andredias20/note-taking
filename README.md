<p align="center">
  <img src="assets/icon.svg" width="72" height="72" alt="Notecraft Icon" />
</p>

<h1 align="center">Notecraft</h1>

<p align="center">
  <strong>A multi-user, Notion-like note-taking workspace with a built-in authenticated Model Context Protocol (MCP) server — built on Laravel for Go.</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Laravel_for_Go-v0.2.0-FF2D20?style=flat-square&logo=laravel&logoColor=white" alt="Laravel for Go" />
  <img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.27" />
  <img src="https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/Inertia.js-v3-9553E9?style=flat-square" alt="Inertia v3" />
  <img src="https://img.shields.io/badge/Tailwind_CSS-v4-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white" alt="Tailwind CSS v4" />
  <img src="https://img.shields.io/badge/PostgreSQL-17-4169E1?style=flat-square&logo=postgresql&logoColor=white" alt="PostgreSQL 17" />
  <img src="https://img.shields.io/badge/MCP-Streamable_HTTP-10B981?style=flat-square" alt="MCP Enabled" />
  <img src="https://img.shields.io/badge/Docker-87MB_Multi--Stage-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker" />
</p>

---

## Screenshots

### Desktop Editor (Dark & Light Mode)

<p align="center">
  <img src="assets/screenshots/editor-dark.png" alt="Notecraft Desktop Block Editor — Dark Mode" width="100%" />
</p>

<details>
  <summary>View Light Mode & Login Screen</summary>
  <br />
  <p align="center">
    <img src="assets/screenshots/editor-light.png" alt="Notecraft Desktop Block Editor — Light Mode" width="100%" />
  </p>
  <p align="center">
    <img src="assets/screenshots/login.png" alt="Notecraft Login Page" width="80%" />
  </p>
</details>

### Built-in MCP Integrations & Mobile-Ready Workspace

<table>
  <tr>
    <td width="68%" valign="top">
      <img src="assets/screenshots/mcp-integrations.png" alt="MCP Integrations, Scoped Tokens & Audit Log" width="100%" />
      <p align="center"><sub>Scoped MCP Bearer tokens, one-click JSON config, and Audit Log</sub></p>
    </td>
    <td width="32%" valign="top">
      <img src="assets/screenshots/mobile-editor.png" alt="Notecraft Mobile-Ready Editor" width="100%" />
      <p align="center"><sub>Responsive mobile drawer & touch block toolbar</sub></p>
    </td>
  </tr>
</table>

---

## Features

- **Notion-Like Workspace & Block Editor**
  - Collapsible sidebar (slide-over drawer on mobile), workspace switcher, favorites, recursive nested pages, and Trash/Restore.
  - 12 block types: `paragraph`, `heading_1`, `heading_2`, `heading_3`, `bullet_list`, `numbered_list`, `todo`, `quote`, `callout`, `code` (language selector), `toggle`, and `divider`.
  - Floating `/` slash command menu, keyboard navigation (`Enter`, `Backspace`, `ArrowUp`/`ArrowDown`), touch toolbar on mobile, cover banners, emoji icons, and debounced auto-save.
  - `Cmd+K` / `Ctrl+K` quick full-text search across page titles and block content.
  - Light & Dark mode with instant persistence.
- **Multi-User Accounts, Workspaces & Security**
  - Registration (auto-bootstraps a personal workspace & welcome page), rate-limited Login (`5 attempts/min` per email+IP), Logout with Inertia history clearing.
  - Multi-user workspaces with **Owner / Editor / Viewer** RBAC roles and member invitation by email.
  - Account profile & password management (changing password signs out other sessions).
  - CSRF protection, bcrypt hashing (cost 12), HTTP-only cookies, and security headers (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`).
- **Built-in Authenticated MCP Server (`/api/mcp`)**
  - Streamable HTTP JSON-RPC 2.0 endpoint (`POST /api/mcp`).
  - Scoped `ntk_...` Bearer tokens stored as SHA-256 hashes, optional workspace restriction, configurable expiration, one-time reveal, instant revocation, and full audit logging.
  - 10 MCP tools + 2 MCP resources with strict scope and workspace RBAC enforcement.
- **Spec-Driven Development (`specs/`)**
  - Structured specifications in [`specs/`](specs/) designed for clean collaboration and sub-agent workflows.
- **Optimized Multi-Stage Docker Build**
  - 3-stage BuildKit `Dockerfile` (`node:22-alpine` Vite Plus assets → `golang:alpine` stripped static binary → `alpine:3.21` non-root runtime, **~87 MB** image) with automatic database migrations and `/up` healthcheck.

---

## Architecture

```mermaid
flowchart LR
    Browser["Web / Mobile Browser<br/>(Inertia v3 + React 19 + Tailwind v4)"] -->|Session + CSRF| App["Notecraft<br/>Laravel for Go (go.laravel.com v0.2.0)"]
    MCP["AI Agents / MCP Clients<br/>(Claude, Cursor, T3 Code)"] -->|POST /api/mcp<br/>Bearer ntk_...| App
    App -->|pgx / SQL + Migrations| DB[("PostgreSQL 17")]
```

---

## Quick Start (Docker Compose)

```bash
git clone https://github.com/andredias20/note-taking.git
cd note-taking

# Build optimized multi-stage image and start PostgreSQL 17 + Notecraft
docker compose up -d --build
```

Once healthy, open **[http://localhost:8000](http://localhost:8000)** and create your account. Database migrations run automatically on container startup.

### Useful `Makefile` Commands

| Command | Description |
|---------|-------------|
| `make up` | Build and start the full stack in detached mode |
| `make down` | Stop containers |
| `make logs` | Tail container logs |
| `make migrate` | Run pending migrations inside the app container |
| `make test` | Run Go MCP unit tests (`handlers/mcp`) |
| `make types` | Run TypeScript typecheck (`tsc --noEmit`) |
| `make clean` | Stop containers and remove volumes |

---

## Connecting an MCP Client

1. Sign in and open **MCP Integrations** from the sidebar (`/settings/integrations`).
2. Generate a token with the desired scopes (`workspaces:read`, `pages:read`, `pages:write`, `blocks:write`) and optional workspace restriction.
3. Add Notecraft to your MCP client config (Claude Desktop, Cursor, T3 Code, etc.):

```json
{
  "mcpServers": {
    "notecraft": {
      "url": "http://localhost:8000/api/mcp",
      "headers": {
        "Authorization": "Bearer ntk_your_integration_token"
      }
    }
  }
}
```

### Available MCP Tools & Resources

| Tool / Resource | Required Scope | Workspace Role | Description |
|-----------------|---------------|----------------|-------------|
| `list_workspaces` | `workspaces:read` | Any member | List accessible workspaces |
| `list_pages` | `pages:read` | Any member | List pages in a workspace |
| `search_pages` | `pages:read` | Any member | Search page titles and block content |
| `get_page` | `pages:read` | Any member | Get page metadata, structured blocks & markdown |
| `create_page` | `pages:write` | Owner / Editor | Create a page with optional initial blocks |
| `update_page` | `pages:write` | Owner / Editor | Update title, icon, parent, favorite, or archive state |
| `delete_page` | `pages:write` | Owner / Editor | Move a page to trash (archive) |
| `append_blocks` | `blocks:write` | Owner / Editor | Append typed blocks to a page |
| `update_block` | `blocks:write` | Owner / Editor | Update a block's type, content, or properties |
| `delete_block` | `blocks:write` | Owner / Editor | Delete a block from a page |
| `note://workspaces` | `workspaces:read` | Any member | JSON resource of accessible workspaces |
| `note://pages/{id}` | `pages:read` | Any member | Markdown resource of a page |

---

## Spec-Driven Development (`specs/`)

| Spec | Scope |
|------|-------|
| [`specs/00-overview.md`](specs/00-overview.md) | Architecture, tech stack, folder layout & ports |
| [`specs/01-database-schema.md`](specs/01-database-schema.md) | PostgreSQL 17 tables, UUIDs, JSONB & indexes |
| [`specs/02-auth-and-security.md`](specs/02-auth-and-security.md) | Auth flows, rate limiting, RBAC & MCP token auth |
| [`specs/03-handlers-and-routes.md`](specs/03-handlers-and-routes.md) | Web, App-API & API routes + Inertia shared props |
| [`specs/04-mcp-server.md`](specs/04-mcp-server.md) | Streamable HTTP JSON-RPC 2.0 MCP server contract |
| [`specs/05-frontend-inertia.md`](specs/05-frontend-inertia.md) | Inertia v3 + React 19 Notion-like UI & block editor |
| [`specs/06-docker-compose.md`](specs/06-docker-compose.md) | Multi-stage Dockerfile, entrypoint & Compose stack |

---

## Project Structure

```text
├── .github/workflows/ci.yml   # GitHub Actions CI (Go tests, TS check, Vite & Docker build)
├── assets/screenshots/        # README screenshots
├── specs/                     # Spec-Driven Development documents
├── bootstrap/                 # Laravel Go options, Inertia props & security headers
├── database/migrations/       # Forward-only PostgreSQL migrations
├── models/                    # Domain models & auth.Ability RBAC policies
├── services/                  # Workspace bootstrap & cryptographic token generation
├── handlers/
│   ├── auth/                  # Login (rate-limited), Register, Logout
│   ├── account/               # Profile & password settings
│   ├── workspaces/            # Workspaces & multi-user member management
│   ├── pages/                 # Page CRUD, search & archive
│   ├── blocks/                # Transactional block sync
│   ├── integrations/          # MCP token creation, revocation & audit logs
│   └── mcp/                   # Built-in Streamable HTTP MCP JSON-RPC 2.0 server
├── routes/                    # web.go & api.go
├── resources/js/              # Inertia + React 19 + TypeScript + Tailwind v4 UI
├── docker/entrypoint.sh       # Auto-migrations & startup script
├── Dockerfile                 # Multi-stage optimized production build
├── compose.yaml               # App + PostgreSQL 17 with healthchecks
└── Makefile                   # Developer shortcuts
```

---

## License

MIT — see [LICENSE.md](LICENSE.md).
