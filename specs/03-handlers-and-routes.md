# 03 — Handlers & Routes Specification (Laravel Go)

## Web Routes (`routes/web.go`)
- `GET /` -> If authenticated, redirects to user's first workspace `/w/{slug}`; else redirects to `/login`.
- Guest group (`auth.Guest{RedirectTo: "/"}`):
  - `GET /login` -> `auth.ShowLogin` (Inertia `Auth/Login`)
  - `POST /login` -> `auth.Login`
  - `GET /register` -> `auth.ShowRegister` (Inertia `Auth/Register`)
  - `POST /register` -> `auth.Register`
- Authenticated group (`auth.Require{RedirectTo: "/login"}`):
  - `POST /logout` -> `auth.Logout`
  - `GET /w/{slug}` -> `workspaces.Show` (redirects to first active page or renders empty workspace)
  - `GET /w/{slug}/pages/{pageId}` -> `pages.Show` (Inertia `Workspace/PageEditor`)
  - `GET /w/{slug}/settings` -> `workspaces.Settings` (Inertia `Settings/Workspace`)
  - `POST /workspaces` -> `workspaces.Store`
  - `PATCH /workspaces/{workspaceId}` -> `workspaces.Update`
  - `POST /workspaces/{workspaceId}/members` -> `workspaces.InviteMember`
  - `PATCH /workspaces/{workspaceId}/members/{memberId}` -> `workspaces.UpdateMember`
  - `DELETE /workspaces/{workspaceId}/members/{memberId}` -> `workspaces.RemoveMember`
  - `GET /settings/account` -> `account.Edit` (Inertia `Settings/Account`)
  - `PATCH /settings/account/profile` -> `account.UpdateProfile`
  - `PATCH /settings/account/password` -> `account.UpdatePassword`
  - `GET /settings/integrations` -> `integrations.Index` (Inertia `Settings/Integrations`)
  - `POST /settings/integrations/tokens` -> `integrations.Store`
  - `DELETE /settings/integrations/tokens/{tokenId}` -> `integrations.Destroy`

  App interactive JSON endpoints (under Web middleware so session + CSRF work seamlessly with `fetch` / Inertia):
  - `GET /app-api/workspaces/{workspaceId}/pages` -> `pages.Index`
  - `GET /app-api/workspaces/{workspaceId}/search` -> `pages.Search` (`?q=...`)
  - `POST /app-api/workspaces/{workspaceId}/pages` -> `pages.Store`
  - `PATCH /app-api/pages/{pageId}` -> `pages.Update`
  - `DELETE /app-api/pages/{pageId}` -> `pages.Destroy` (archives if active; permanently deletes if already archived)
  - `PUT /app-api/pages/{pageId}/blocks` -> `blocks.Sync` (transactional replace/upsert of ordered blocks)

## API Routes (`routes/api.go`)
(Mounted under `/api` by Laravel Go — stateless, no CSRF session middleware):
- `GET /api/version` -> `{"name":"Notecraft","laravel":"..."}`
- `POST /api/mcp` -> `mcp.Handle` (Streamable HTTP MCP JSON-RPC 2.0 endpoint, Bearer token auth)
- `GET /api/mcp` -> `405 Method Not Allowed` with `Allow: POST`
- `OPTIONS /api/mcp` -> CORS preflight (`204 No Content`)

## Inertia Shared Props (`bootstrap/app.go`)
Shared on every Inertia response:
- `appName`: `config.From(r).App.Name`
- `mcpEndpoint`: `APP_URL + "/api/mcp"`
- `auth.user`: `models.CurrentUser(r)` (nil when guest)
- `flash.status`: `r.Session().Get("status")`
- `flash.error`: `r.Session().Get("error")`
- `flash.newToken`: `r.Session().Get("new_token")` (one-time plaintext MCP token)
