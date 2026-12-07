package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPagesAndBlocksTables(ctx context.Context) error {
	err := schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("workspace_id").References("workspaces").CascadeOnDelete()
		table.UUID("parent_id").Nullable()
		table.String("title").Length(255).Default("Untitled")
		table.String("icon").Length(32).Nullable().Default("📄")
		table.String("cover_color").Length(64).Nullable()
		table.Integer("position").Default(0)
		table.Boolean("is_favorite").Default(false)
		table.Boolean("is_archived").Default(false)
		table.Timestamp("archived_at").Nullable()
		table.ForeignID("created_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("workspace_id", "parent_id", "position")
		table.Index("workspace_id", "is_archived")
	})
	if err != nil {
		return err
	}

	// Self-referencing FK added after the primary key constraint exists on pages.
	err = schema.Alter(ctx, "pages", func(table *schema.Blueprint) {
		table.Foreign("parent_id").References("pages", "id").NullOnDelete()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "blocks", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("page_id").References("pages").CascadeOnDelete()
		table.String("type").Length(32).Default("paragraph")
		table.Text("content").Default("")
		table.JSONB("properties").Default("{}")
		table.Integer("position").Default(0)
		table.Timestamps()

		table.Index("page_id", "position")
	})
}
