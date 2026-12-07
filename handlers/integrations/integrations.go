package integrations

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type CreateTokenForm struct {
	Name          string   `json:"name"`
	WorkspaceID   *string  `json:"workspace_id"`
	Scopes        []string `json:"scopes"`
	ExpiresInDays int      `json:"expires_in_days"`
}

func (f *CreateTokenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Scopes, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	workspaces, err := models.UserWorkspaces(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	var activeWorkspace *models.WorkspaceSummary
	pages := []models.PageSummary{}
	if len(workspaces) > 0 {
		activeWorkspace = &workspaces[0]
		pages, err = db.Select[models.PageSummary](
			r,
			`select id, parent_id, title, icon, is_favorite, is_archived, position
			 from pages where workspace_id = ? order by position asc, created_at asc`,
			activeWorkspace.ID,
		)
		if err != nil {
			return web.Fail(err)
		}
	}

	tokens, err := db.Select[models.IntegrationTokenView](
		r,
		`select t.id, t.name, t.token_prefix, t.workspace_id, w.name as workspace_name,
		        t.scopes, t.last_used_at, t.expires_at, t.revoked_at, t.created_at
		 from integration_tokens t
		 left join workspaces w on w.id = t.workspace_id
		 where t.user_id = ?
		 order by t.created_at desc`,
		user.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	auditLogs, err := db.Select[models.McpAuditLog](
		r,
		`select id, token_id, user_id, workspace_id, method, tool_name, status, ip_address, created_at
		 from mcp_audit_logs
		 where user_id = ?
		 order by created_at desc
		 limit 30`,
		user.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Integrations", inertia.Props{
		"workspaces": workspaces,
		"workspace":  activeWorkspace,
		"pages":      pages,
		"tokens":     tokens,
		"auditLogs":  auditLogs,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[CreateTokenForm]()
	if err != nil {
		return web.Fail(err)
	}

	validScopes := make([]string, 0, len(form.Scopes))
	for _, s := range form.Scopes {
		if models.IsValidMcpScope(s) {
			validScopes = append(validScopes, s)
		}
	}
	if len(validScopes) == 0 {
		return web.Invalid("scopes", "Select at least one valid MCP scope.")
	}

	var wsID *string
	if form.WorkspaceID != nil && strings.TrimSpace(*form.WorkspaceID) != "" {
		id := strings.TrimSpace(*form.WorkspaceID)
		if _, err := uuid.Parse(id); err != nil {
			return web.Invalid("workspace_id", "Invalid workspace ID.")
		}
		role, err := models.WorkspaceRole(r, id, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if !models.CanViewRole(role) {
			return web.Invalid("workspace_id", "You do not belong to that workspace.")
		}
		wsID = &id
	}

	gen, err := services.GenerateIntegrationToken()
	if err != nil {
		return web.Fail(err)
	}

	scopesJSON, err := json.Marshal(validScopes)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now().UTC()
	var expiresAt *time.Time
	if form.ExpiresInDays > 0 {
		exp := now.Add(time.Duration(form.ExpiresInDays) * 24 * time.Hour)
		expiresAt = &exp
	}

	if _, err := db.Exec(
		r,
		`insert into integration_tokens (id, user_id, workspace_id, name, token_prefix, token_hash, scopes, expires_at, created_at, updated_at)
		 values (?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?, ?)`,
		uuid.NewString(), user.ID, wsID, strings.TrimSpace(form.Name), gen.Prefix, gen.Hash, string(scopesJSON), expiresAt, now, now,
	); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "newToken", gen.Raw)
	inertia.Flash(r, "status", "Integration token created. Copy it now — it won't be shown again.")
	return web.Redirect("/settings/integrations")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tokenID := r.PathValue("tokenId")
	if _, err := uuid.Parse(tokenID); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	res, err := db.Exec(
		r,
		"update integration_tokens set revoked_at = now(), updated_at = now() where id = ? and user_id = ? and revoked_at is null",
		tokenID, user.ID,
	)
	if err != nil {
		return web.Fail(err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return web.Abort(http.StatusNotFound)
	}

	inertia.Flash(r, "status", "Integration token revoked.")
	return web.Redirect("/settings/integrations")
}
