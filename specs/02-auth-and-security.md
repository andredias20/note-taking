# 02 — Authentication, Multi-User Accounts & Security

## Web Authentication (Laravel Go `go.laravel.com/auth` + `go.laravel.com/hash`)
1. **Register (`GET /register`, `POST /register`)**:
   - Guest-only middleware (`auth.Guest`).
   - Validates `name` (required, max 120), `email` (required, email, unique in `users`), `password` (required, min 8, confirmed).
   - Hashes password with `hash.Make(password)` (bcrypt).
   - Creates `User`, logs in via `auth.Login(r, user)`, regenerates session.
   - Calls `services.BootstrapUserWorkspace(ctx, user)` to create a personal workspace (`"{Name}'s Workspace"`), add `workspace_members` row (`role = "owner"`), and seed a "Getting Started" page with rich Notion-style blocks.
   - Redirects to `/w/{slug}`.
2. **Login (`GET /login`, `POST /login`)**:
   - Guest-only middleware (`auth.Guest`).
   - Rate-limited via `go.laravel.com/ratelimit` (5 attempts per minute per `email|ip`).
   - Verifies email + password (`auth.Attempt` or `hash.Check`), generic error message `"Invalid credentials."` on failure.
   - Supports `remember` boolean.
   - Redirects to intended URL or user's primary workspace `/w/{slug}`.
3. **Logout (`POST /logout`)**:
   - Authenticated route (`auth.Require`).
   - Calls `auth.Logout(r)` and redirects to `/login`.
4. **Account & Security Settings (`GET /settings/account`)**:
   - `PATCH /settings/account/profile` — update `name` and `email` (unique except self).
   - `PATCH /settings/account/password` — verifies `current_password` with `hash.Check`, updates hashed password.

## Multi-User Workspaces & RBAC (`models/authorization.go`)
- Roles: `owner`, `editor`, `viewer`.
- Helpers:
  - `models.WorkspaceRole(ctx, workspaceID, userID) (string, error)`
  - `models.CanViewWorkspace(role string) bool` -> `owner`, `editor`, `viewer`
  - `models.CanEditWorkspace(role string) bool` -> `owner`, `editor`
  - `models.CanManageWorkspace(role string) bool` -> `owner`
- Non-members receive HTTP `403 Forbidden` (or JSON-RPC `-32003` in MCP).
- Viewers can read pages/blocks but cannot create/update/archive/delete pages or sync blocks (`403`).
- Owners can invite existing registered users by email, change roles, remove members (cannot remove the last owner), and rename workspace.

## MCP Integration Auth Contract
1. **Token Generation (`services/tokens.go`)**:
   - Format: `ntk_` + 64 lowercase hex chars (32 bytes from `crypto/rand`).
   - `token_prefix`: first 12 chars (`ntk_` + 8 hex chars).
   - `token_hash`: `sha256.Sum256([]byte(rawToken))` encoded as 64 lowercase hex chars.
   - Plaintext token is flashed once to the Inertia response on creation and NEVER stored in DB.
   - Scopes: subset of `["workspaces:read", "pages:read", "pages:write", "blocks:write"]`.
   - Optional `workspace_id` restriction and optional `expires_in_days` (7, 30, 90, 365, or 0 for never).
2. **Token Verification (`handlers/mcp/auth.go`)**:
   - Header: `Authorization: Bearer <token>`.
   - Missing/invalid -> HTTP `401 Unauthorized` with `WWW-Authenticate: Bearer realm="notecraft-mcp"`.
   - SHA-256 hash lookup in `integration_tokens` joined with `users`.
   - Reject (`401`) if missing, `revoked_at IS NOT NULL`, or `expires_at <= NOW()`.
   - Updates `last_used_at = NOW()`.
   - Enforces scopes, optional `workspace_id` restriction, and `workspace_members` RBAC on every tool/resource call.
   - Logs every `tools/call` and `resources/read` to `mcp_audit_logs`.

## Security Headers Middleware (`bootstrap/security.go`)
Applied globally to web routes:
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Referrer-Policy: strict-origin-when-cross-origin`
