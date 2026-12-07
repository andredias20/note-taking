# 05 — Inertia + React + TypeScript Notion-Like Frontend

## Pages (`resources/js/pages/`)
1. `Auth/Login.tsx`: Clean Notion-inspired centered auth card (email, password, remember me, validation errors, link to register).
2. `Auth/Register.tsx`: Registration form (name, email, password, confirm password, validation errors, link to login).
3. `Workspace/PageEditor.tsx`:
   - Wrapped in `AppShell` (collapsible sidebar, workspace switcher + create workspace modal, favorites, recursive nested page tree with `+` child page creation, Trash/Archived drawer, `Cmd+K` / `Ctrl+K` quick search modal, theme toggle dark/light, links to Workspace Settings, MCP Integrations, Account Settings, Logout).
   - Main canvas:
     - Optional cover banner (preset Notion-style gradients) + button to add/change/remove cover.
     - Clickable emoji icon picker.
     - Breadcrumb trail + Favorite star + Archive/Restore button + Save status badge ("Saved", "Saving...", "View only").
     - Inline auto-saving page title input.
     - **BlockEditor** component (`resources/js/components/BlockEditor.tsx`):
       - Supports all 12 block types: `paragraph`, `heading_1`, `heading_2`, `heading_3`, `bullet_list`, `numbered_list`, `todo`, `quote`, `callout`, `code`, `divider`, `toggle`.
       - Floating **Slash Command Menu** (`/`) to filter & switch/insert block types.
       - Keyboard navigation (`Enter` new block, `Backspace` on empty block deletes & focuses previous, `ArrowUp`/`ArrowDown` moves between blocks).
       - Hover block gutter (`+` add below, `↑`/`↓` reorder, type menu, delete).
       - Debounced auto-save (`500ms`) via `PUT /app-api/pages/{id}/blocks` with CSRF token from `XSRF-TOKEN` cookie.
       - Read-only mode when user's role is `viewer`.
4. `Settings/Workspace.tsx`: Rename workspace, change icon, invite existing user by email + role (`owner`/`editor`/`viewer`), change member roles, remove members.
5. `Settings/Account.tsx`: Update profile (name, email) and change password (current password + new password + confirm).
6. `Settings/Integrations.tsx`:
   - Create scoped MCP integration token (name, optional workspace restriction, scopes checkboxes, expiration dropdown).
   - One-time plaintext token reveal banner with Copy button + ready-to-paste MCP client JSON snippet pointing to `mcpEndpoint`.
   - Active/revoked tokens table with last-used timestamp and Revoke button.
   - Recent MCP audit log table.
7. `Error.tsx`: Clean error page (403, 404, 500).
