# 04 — Built-in MCP Server Specification (`handlers/mcp`)

## Transport & Protocol
- Endpoint: `POST /api/mcp` (Streamable HTTP JSON-RPC 2.0).
- Auth: `Authorization: Bearer ntk_<64_hex>` verified via SHA-256 against `integration_tokens`.
- Methods:
  - `initialize`: returns `protocolVersion` (`"2025-03-26"` or echoed client version), `capabilities: { tools: {}, resources: {} }`, `serverInfo: { name: "notecraft-mcp", version: "1.0.0" }`.
  - `notifications/initialized`: returns `202 Accepted`.
  - `ping`: returns `{}`.
  - `tools/list`: returns all 10 tools with JSON Schema `inputSchema`.
  - `tools/call`: executes requested tool with scope + workspace restriction + RBAC checks, writes `mcp_audit_logs`, returns `{ content: [{ type: "text", text: "..." }], isError: bool }`.
  - `resources/list`: returns `note://workspaces` and accessible pages `note://pages/{id}`.
  - `resources/read`: returns workspace list JSON or page markdown for `note://pages/{id}`.

## MCP Tools
| Tool | Scope | Workspace Role | Input Arguments |
|------|-------|---------------|-----------------|
| `list_workspaces` | `workspaces:read` | any member | `{}` |
| `list_pages` | `pages:read` | any member | `{ workspace_id, parent_id?, include_archived? }` |
| `search_pages` | `pages:read` | any member | `{ query, workspace_id?, limit? }` |
| `get_page` | `pages:read` | any member | `{ page_id }` |
| `create_page` | `pages:write` | owner/editor | `{ workspace_id, title, parent_id?, icon?, blocks?: [{type, content, properties?}] }` |
| `update_page` | `pages:write` | owner/editor | `{ page_id, title?, icon?, parent_id?, is_favorite?, is_archived? }` |
| `delete_page` | `pages:write` | owner/editor | `{ page_id }` (archives page) |
| `append_blocks` | `blocks:write` | owner/editor | `{ page_id, blocks: [{type, content, properties?}] }` |
| `update_block` | `blocks:write` | owner/editor | `{ block_id, type?, content?, properties? }` |
| `delete_block` | `blocks:write` | owner/editor | `{ block_id }` |
