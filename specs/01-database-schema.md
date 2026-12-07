# 01 — Database Schema Contract (Laravel Go Migrations)

Database: **PostgreSQL 17** via `go.laravel.com/schema`.
All migrations are registered in `database/migrations/migrations.go`.

## Tables

### 1. `users` & `sessions` (Existing `0001_01_01_000000_create_users_table.go`)
- `users`: `id` (bigserial), `name`, `email` (unique), `email_verified_at`, `password`, `remember_token`, `created_at`, `updated_at`.
- `sessions`: `id` (primary), `user_id` (nullable, indexed), `ip_address`, `user_agent`, `payload`, `last_activity`.

### 2. `cache` & `cache_locks` (`0001_01_01_000003_create_cache_table.go`)
- `cache`: `key` (string primary), `value` (text), `expiration` (integer, index).
- `cache_locks`: `key` (string primary), `owner` (string), `expiration` (integer).
(Required for `CACHE_STORE=database` and rate limiting!)

### 3. `workspaces` & `workspace_members` (`2026_12_06_000001_create_workspaces_tables.go`)
- `workspaces`:
  - `id` `uuid` primary
  - `name` `string` (120)
  - `slug` `string` (140) unique
  - `icon` `string` (32) default `'📝'`
  - `owner_id` `biginteger` -> FK `users(id)` cascade delete
  - `created_at`, `updated_at`
- `workspace_members`:
  - `id` `bigserial` primary
  - `workspace_id` `uuid` -> FK `workspaces(id)` cascade delete
  - `user_id` `biginteger` -> FK `users(id)` cascade delete
  - `role` `string` (20) default `'editor'` (`'owner'`, `'editor'`, `'viewer'`)
  - `created_at`, `updated_at`
  - unique index `(workspace_id, user_id)`

### 4. `pages` & `blocks` (`2026_12_06_000002_create_pages_and_blocks_tables.go`)
- `pages`:
  - `id` `uuid` primary
  - `workspace_id` `uuid` -> FK `workspaces(id)` cascade delete
  - `parent_id` `uuid` nullable -> FK `pages(id)` set null on delete
  - `title` `string` (255) default `'Untitled'`
  - `icon` `string` (32) nullable default `'📄'`
  - `cover_color` `string` (64) nullable
  - `position` `integer` default `0`
  - `is_favorite` `boolean` default `false`
  - `is_archived` `boolean` default `false`
  - `archived_at` `timestamp` nullable
  - `created_by` `biginteger` nullable -> FK `users(id)` set null on delete
  - `updated_by` `biginteger` nullable -> FK `users(id)` set null on delete
  - `created_at`, `updated_at`
  - indexes: `(workspace_id, parent_id, position)`, `(workspace_id, is_archived)`
- `blocks`:
  - `id` `uuid` primary
  - `page_id` `uuid` -> FK `pages(id)` cascade delete
  - `type` `string` (32) default `'paragraph'`
    - Allowed: `paragraph`, `heading_1`, `heading_2`, `heading_3`, `bullet_list`, `numbered_list`, `todo`, `quote`, `callout`, `code`, `divider`, `toggle`
  - `content` `text` default `''`
  - `properties` `jsonb` default `'{}'`
  - `position` `integer` default `0`
  - `created_at`, `updated_at`
  - index: `(page_id, position)`

### 5. `integration_tokens` & `mcp_audit_logs` (`2026_12_06_000003_create_mcp_tables.go`)
- `integration_tokens`:
  - `id` `uuid` primary
  - `user_id` `biginteger` -> FK `users(id)` cascade delete
  - `workspace_id` `uuid` nullable -> FK `workspaces(id)` cascade delete
  - `name` `string` (120)
  - `token_prefix` `string` (16) (first 12 chars of raw token, e.g. `ntk_a1b2c3d4`)
  - `token_hash` `string` (64) unique (`SHA-256` lowercase hex)
  - `scopes` `jsonb` default `'["workspaces:read","pages:read","pages:write","blocks:write"]'`
  - `last_used_at` `timestamp` nullable
  - `expires_at` `timestamp` nullable
  - `revoked_at` `timestamp` nullable
  - `created_at`, `updated_at`
  - index: `(user_id, revoked_at)`
- `mcp_audit_logs`:
  - `id` `uuid` primary
  - `token_id` `uuid` nullable -> FK `integration_tokens(id)` set null on delete
  - `user_id` `biginteger` nullable -> FK `users(id)` set null on delete
  - `workspace_id` `uuid` nullable -> FK `workspaces(id)` set null on delete
  - `method` `string` (64)
  - `tool_name` `string` (64) nullable
  - `status` `string` (20) (`ok`, `error`, `denied`)
  - `ip_address` `string` (64) nullable
  - `created_at` `timestamp`
  - index: `(user_id, created_at)`
