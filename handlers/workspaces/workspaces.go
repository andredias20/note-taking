package workspaces

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type StoreWorkspaceForm struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

func (f *StoreWorkspaceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Icon, rule.Max(32)),
	)
}

type UpdateWorkspaceForm struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

func (f *UpdateWorkspaceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Icon, rule.Max(32)),
	)
}

type InviteMemberForm struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *InviteMemberForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Role, rule.Required, rule.In("owner", "editor", "viewer")),
	)
}

type UpdateMemberForm struct {
	Role string `json:"role"`
}

func (f *UpdateMemberForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In("owner", "editor", "viewer")),
	)
}

func Home(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Redirect("/login")
	}

	workspaces, err := models.UserWorkspaces(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(workspaces) == 0 {
		ws, err := services.BootstrapUserWorkspace(r, user)
		if err != nil {
			return web.Fail(err)
		}
		return web.Redirect("/w/" + ws.Slug)
	}

	return web.Redirect("/w/" + workspaces[0].Slug)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	slug := r.PathValue("slug")

	ws, err := db.SelectOne[models.WorkspaceSummary](
		r,
		`select w.id, w.name, w.slug, w.icon, wm.role
		 from workspaces w
		 join workspace_members wm on wm.workspace_id = w.id
		 where w.slug = ? and wm.user_id = ?`,
		slug, user.ID,
	)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	// Redirect to first active page if one exists
	firstPageID, err := db.SelectOne[string](
		r,
		`select id from pages
		 where workspace_id = ? and is_archived = false
		 order by is_favorite desc, position asc, created_at asc
		 limit 1`,
		ws.ID,
	)
	if err == nil && firstPageID != "" {
		return web.Redirect("/w/" + ws.Slug + "/pages/" + firstPageID)
	}

	workspaces, err := models.UserWorkspaces(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	pages, err := db.Select[models.PageSummary](
		r,
		`select id, parent_id, title, icon, is_favorite, is_archived, position
		 from pages where workspace_id = ? order by position asc, created_at asc`,
		ws.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workspace/PageEditor", inertia.Props{
		"workspaces": workspaces,
		"workspace":  ws,
		"pages":      pages,
		"activePage": nil,
		"blocks":     []models.Block{},
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreWorkspaceForm]()
	if err != nil {
		return web.Fail(err)
	}

	icon := strings.TrimSpace(form.Icon)
	if icon == "" {
		icon = "📝"
	}
	now := time.Now().UTC()
	wsID := uuid.NewString()
	slug := services.MakeSlug(form.Name)
	pageID := uuid.NewString()

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Exec(ctx,
			`insert into workspaces (id, name, slug, icon, owner_id, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, ?)`,
			wsID, strings.TrimSpace(form.Name), slug, icon, user.ID, now, now,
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
			`insert into pages (id, workspace_id, title, icon, position, is_favorite, is_archived, created_by, updated_by, created_at, updated_at)
			 values (?, ?, ?, ?, 0, false, false, ?, ?, ?, ?)`,
			pageID, wsID, "Getting Started", "📄", user.ID, user.ID, now, now,
		); err != nil {
			return err
		}
		_, err := db.Exec(ctx,
			`insert into blocks (id, page_id, type, content, properties, position, created_at, updated_at)
			 values (?, ?, 'paragraph', '', '{}'::jsonb, 0, ?, ?)`,
			uuid.NewString(), pageID, now, now,
		)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Workspace created.")
	return web.Redirect("/w/" + slug + "/pages/" + pageID)
}

func Update(r *web.Request) *web.Response {
	wsID := r.PathValue("workspaceId")
	if err := auth.Authorize(r, models.ManageWorkspace(wsID)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateWorkspaceForm]()
	if err != nil {
		return web.Fail(err)
	}

	icon := strings.TrimSpace(form.Icon)
	if icon == "" {
		icon = "📝"
	}

	if _, err := db.Exec(
		r,
		"update workspaces set name = ?, icon = ?, updated_at = now() where id = ?",
		strings.TrimSpace(form.Name), icon, wsID,
	); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Workspace updated.")
	return web.Back()
}

func Settings(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	slug := r.PathValue("slug")

	ws, err := db.SelectOne[models.WorkspaceSummary](
		r,
		`select w.id, w.name, w.slug, w.icon, wm.role
		 from workspaces w
		 join workspace_members wm on wm.workspace_id = w.id
		 where w.slug = ? and wm.user_id = ?`,
		slug, user.ID,
	)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	workspaces, err := models.UserWorkspaces(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	pages, err := db.Select[models.PageSummary](
		r,
		`select id, parent_id, title, icon, is_favorite, is_archived, position
		 from pages where workspace_id = ? order by position asc, created_at asc`,
		ws.ID,
	)
	if err != nil {
		return web.Fail(err)
	}
	members, err := db.Select[models.WorkspaceMemberDetail](
		r,
		`select wm.id, u.id as user_id, u.name, u.email, wm.role
		 from workspace_members wm
		 join users u on u.id = wm.user_id
		 where wm.workspace_id = ?
		 order by wm.created_at asc`,
		ws.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Workspace", inertia.Props{
		"workspaces": workspaces,
		"workspace":  ws,
		"pages":      pages,
		"members":    members,
	})
}

func InviteMember(r *web.Request) *web.Response {
	wsID := r.PathValue("workspaceId")
	if err := auth.Authorize(r, models.ManageWorkspace(wsID)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[InviteMemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	targetUser, err := db.SelectOne[models.User](r, "select * from users where email = ?", form.Email)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Invalid("email", "No registered user found with that email address.")
		}
		return web.Fail(err)
	}

	existing, err := db.SelectOne[int64](
		r,
		"select count(*) from workspace_members where workspace_id = ? and user_id = ?",
		wsID, targetUser.ID,
	)
	if err != nil {
		return web.Fail(err)
	}
	if existing > 0 {
		return web.Invalid("email", "This user is already a member of this workspace.")
	}

	now := time.Now().UTC()
	if _, err := db.Exec(
		r,
		`insert into workspace_members (workspace_id, user_id, role, created_at, updated_at)
		 values (?, ?, ?, ?, ?)`,
		wsID, targetUser.ID, form.Role, now, now,
	); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Added "+targetUser.Name+" to the workspace.")
	return web.Back()
}

func UpdateMember(r *web.Request) *web.Response {
	wsID := r.PathValue("workspaceId")
	memberID, err := r.PathInt("memberId")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := auth.Authorize(r, models.ManageWorkspace(wsID)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateMemberForm]()
	if err != nil {
		return web.Fail(err)
	}

	member, err := db.SelectOne[models.WorkspaceMember](
		r,
		"select * from workspace_members where id = ? and workspace_id = ?",
		memberID, wsID,
	)
	if err != nil {
		return web.Fail(err)
	}

	// Prevent demoting the last owner
	if member.Role == models.RoleOwner && form.Role != models.RoleOwner {
		ownerCount, err := db.SelectOne[int64](
			r,
			"select count(*) from workspace_members where workspace_id = ? and role = 'owner'",
			wsID,
		)
		if err != nil {
			return web.Fail(err)
		}
		if ownerCount <= 1 {
			return web.Invalid("role", "A workspace must have at least one owner.")
		}
	}

	if _, err := db.Exec(
		r,
		"update workspace_members set role = ?, updated_at = now() where id = ? and workspace_id = ?",
		form.Role, memberID, wsID,
	); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Member role updated.")
	return web.Back()
}

func RemoveMember(r *web.Request) *web.Response {
	wsID := r.PathValue("workspaceId")
	memberID, err := r.PathInt("memberId")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := auth.Authorize(r, models.ManageWorkspace(wsID)); err != nil {
		return web.Fail(err)
	}

	member, err := db.SelectOne[models.WorkspaceMember](
		r,
		"select * from workspace_members where id = ? and workspace_id = ?",
		memberID, wsID,
	)
	if err != nil {
		return web.Fail(err)
	}

	if member.Role == models.RoleOwner {
		ownerCount, err := db.SelectOne[int64](
			r,
			"select count(*) from workspace_members where workspace_id = ? and role = 'owner'",
			wsID,
		)
		if err != nil {
			return web.Fail(err)
		}
		if ownerCount <= 1 {
			inertia.Flash(r, "error", "Cannot remove the last owner of a workspace.")
			return web.Back()
		}
	}

	if _, err := db.Exec(
		r,
		"delete from workspace_members where id = ? and workspace_id = ?",
		memberID, wsID,
	); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Member removed.")
	return web.Back()
}
