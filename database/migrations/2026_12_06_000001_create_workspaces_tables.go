package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspacesTables(ctx context.Context) error {
	err := schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name").Length(120)
		table.String("slug").Length(140).Unique()
		table.String("icon").Length(32).Default("📝")
		table.ForeignID("owner_id").References("users").CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "workspace_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("workspace_id").References("workspaces").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("role").Length(20).Default("editor")
		table.Timestamps()

		table.Unique("workspace_id", "user_id")
		table.Index("user_id")
	})
}
