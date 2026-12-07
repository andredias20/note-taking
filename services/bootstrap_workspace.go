package services

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/models"
)

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

func MakeSlug(name string) string {
	base := strings.ToLower(strings.TrimSpace(name))
	base = nonAlnumRe.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "workspace"
	}
	if len(base) > 40 {
		base = base[:40]
	}
	suffix := uuid.NewString()[:8]
	return fmt.Sprintf("%s-%s", base, suffix)
}

func BootstrapUserWorkspace(ctx context.Context, user *models.User) (*models.Workspace, error) {
	now := time.Now().UTC()
	wsID := uuid.NewString()
	wsName := fmt.Sprintf("%s's Workspace", strings.TrimSpace(user.Name))
	if wsName == "'s Workspace" {
		wsName = "My Workspace"
	}
	slug := MakeSlug(wsName)

	pageID := uuid.NewString()

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx,
			`insert into workspaces (id, name, slug, icon, owner_id, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?)`,
			wsID, wsName, slug, "📝", user.ID, now, now,
		); err != nil {
			return err
		}

		if _, err := db.Exec(ctx,
			`insert into workspace_members (workspace_id, user_id, role, created_at, updated_at)
			 values (?, ?, ?, ?, ?)`,
			wsID, user.ID, models.RoleOwner, now, now,
		); err != nil {
			return err
		}

		if _, err := db.Exec(ctx,
			`insert into pages (id, workspace_id, parent_id, title, icon, cover_color, position, is_favorite, is_archived, created_by, updated_by, created_at, updated_at)
			 values (?, ?, null, ?, ?, ?, 0, true, false, ?, ?, ?, ?)`,
			pageID, wsID, "Welcome to Notecraft", "✨", "from-indigo-500 via-purple-500 to-pink-500", user.ID, user.ID, now, now,
		); err != nil {
			return err
		}

		welcomeBlocks := []struct {
			bType string
			text  string
			props string
		}{
			{"heading_1", "Your Notion-style workspace, powered by Laravel Go", `{}`},
			{"callout", "Type / on any line to open the slash command menu and insert headings, to-dos, callouts, code blocks, toggles, and more.", `{"icon":"💡"}`},
			{"heading_2", "Quick checklist", `{}`},
			{"todo", "Create a nested sub-page from the sidebar (+ button)", `{"checked":false}`},
			{"todo", "Press Cmd+K (or Ctrl+K) to search across all notes", `{"checked":false}`},
			{"todo", "Invite teammates in Workspace Settings (Owner, Editor, Viewer roles)", `{"checked":false}`},
			{"todo", "Generate an MCP Integration Token in Settings -> MCP Integrations to connect AI agents", `{"checked":false}`},
			{"divider", "", `{}`},
			{"heading_2", "Connect your AI assistant via MCP", `{}`},
			{"paragraph", "Notecraft includes a built-in Model Context Protocol (MCP) server at /api/mcp with scoped Bearer token authentication and audit logging.", `{}`},
			{"code", "{\n  \"mcpServers\": {\n    \"notecraft\": {\n      \"url\": \"http://localhost:8000/api/mcp\",\n      \"headers\": {\n        \"Authorization\": \"Bearer ntk_your_token_here\"\n      }\n    }\n  }\n}", `{"language":"json"}`},
		}

		for idx, blk := range welcomeBlocks {
			if _, err := db.Exec(ctx,
				`insert into blocks (id, page_id, type, content, properties, position, created_at, updated_at)
				 values (?, ?, ?, ?, ?::jsonb, ?, ?, ?)`,
				uuid.NewString(), pageID, blk.bType, blk.text, blk.props, idx, now, now,
			); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &models.Workspace{
		ID:        wsID,
		Name:      wsName,
		Slug:      slug,
		Icon:      "📝",
		OwnerID:   user.ID,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}
