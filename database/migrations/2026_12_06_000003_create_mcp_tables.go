package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMcpTables(ctx context.Context) error {
	err := schema.Create(ctx, "integration_tokens", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignUUID("workspace_id").Nullable().References("workspaces").CascadeOnDelete()
		table.String("name").Length(120)
		table.String("token_prefix").Length(16)
		table.String("token_hash").Length(64).Unique()
		table.JSONB("scopes").Default(`["workspaces:read","pages:read","pages:write","blocks:write"]`)
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "revoked_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "mcp_audit_logs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("token_id").Nullable().References("integration_tokens").NullOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignUUID("workspace_id").Nullable().References("workspaces").NullOnDelete()
		table.String("method").Length(64)
		table.String("tool_name").Length(64).Nullable()
		table.String("status").Length(20)
		table.String("ip_address").Length(64).Nullable()
		table.Timestamp("created_at")

		table.Index("user_id", "created_at")
	})
}
