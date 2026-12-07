package pages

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
)

type StorePageForm struct {
	Title    string  `json:"title"`
	ParentID *string `json:"parent_id"`
	Icon     *string `json:"icon"`
}

func (f *StorePageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.Icon, rule.Max(32)),
	)
}

type UpdatePageForm struct {
	Title      validation.Sometimes[*string] `json:"title"`
	Icon       validation.Sometimes[*string] `json:"icon"`
	CoverColor validation.Sometimes[*string] `json:"cover_color"`
	ParentID   validation.Sometimes[*string] `json:"parent_id"`
	IsFavorite validation.Sometimes[bool]    `json:"is_favorite"`
	IsArchived validation.Sometimes[bool]    `json:"is_archived"`
}

type SearchQuery struct {
	Q string `query:"q"`
}

type SearchResult struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Icon    *string `json:"icon"`
	Snippet string  `json:"snippet"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	slug := r.PathValue("slug")
	pageID := r.PathValue("pageId")

	if _, err := uuid.Parse(pageID); err != nil {
		return web.Abort(http.StatusNotFound)
	}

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

	page, err := db.SelectOne[models.Page](
		r,
		"select * from pages where id = ? and workspace_id = ?",
		pageID, ws.ID,
	)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	blocks, err := db.Select[models.Block](
		r,
		"select * from blocks where page_id = ? order by position asc, created_at asc",
		page.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	workspaces, err := models.UserWorkspaces(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	allPages, err := db.Select[models.PageSummary](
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
		"pages":      allPages,
		"activePage": page,
		"blocks":     blocks,
	})
}

func Index(r *web.Request) *web.Response {
	wsID := r.PathValue("workspaceId")
	if _, err := uuid.Parse(wsID); err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(wsID)); err != nil {
		return web.Fail(err)
	}

	pages, err := db.Select[models.PageSummary](
		r,
		`select id, parent_id, title, icon, is_favorite, is_archived, position
		 from pages where workspace_id = ? order by position asc, created_at asc`,
		wsID,
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"pages": pages})
}

func Search(r *web.Request) *web.Response {
	wsID := r.PathValue("workspaceId")
	if _, err := uuid.Parse(wsID); err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(wsID)); err != nil {
		return web.Fail(err)
	}

	q, _ := r.Query[SearchQuery]()
	term := strings.TrimSpace(q.Q)
	if term == "" {
		results, err := db.Select[SearchResult](
			r,
			`select id, title, icon, '' as snippet
			 from pages
			 where workspace_id = ? and is_archived = false
			 order by updated_at desc limit 15`,
			wsID,
		)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"results": results})
	}

	pattern := "%" + term + "%"
	results, err := db.Select[SearchResult](
		r,
		`select distinct on (p.id)
		   p.id,
		   p.title,
		   p.icon,
		   coalesce(substring(b.content from 1 for 140), '') as snippet
		 from pages p
		 left join blocks b on b.page_id = p.id and b.content ilike ?
		 where p.workspace_id = ? and p.is_archived = false
		   and (p.title ilike ? or b.id is not null)
		 order by p.id, p.updated_at desc
		 limit 20`,
		pattern, wsID, pattern,
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"results": results})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	wsID := r.PathValue("workspaceId")
	if _, err := uuid.Parse(wsID); err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.EditWorkspace(wsID)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StorePageForm]()
	if err != nil {
		return web.Fail(err)
	}

	title := strings.TrimSpace(form.Title)
	if title == "" {
		title = "Untitled"
	}
	icon := "📄"
	if form.Icon != nil && strings.TrimSpace(*form.Icon) != "" {
		icon = strings.TrimSpace(*form.Icon)
	}

	var parentID *string
	if form.ParentID != nil && *form.ParentID != "" {
		if _, err := uuid.Parse(*form.ParentID); err != nil {
			return web.Invalid("parent_id", "Invalid parent page ID.")
		}
		// Ensure parent belongs to the same workspace
		parentCount, err := db.SelectOne[int64](
			r,
			"select count(*) from pages where id = ? and workspace_id = ?",
			*form.ParentID, wsID,
		)
		if err != nil {
			return web.Fail(err)
		}
		if parentCount == 0 {
			return web.Invalid("parent_id", "Parent page not found in this workspace.")
		}
		parentID = form.ParentID
	}

	maxPos, err := db.SelectOne[int](
		r,
		"select coalesce(max(position), -1) from pages where workspace_id = ?",
		wsID,
	)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now().UTC()
	pageID := uuid.NewString()

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Exec(ctx,
			`insert into pages (id, workspace_id, parent_id, title, icon, position, is_favorite, is_archived, created_by, updated_by, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, false, false, ?, ?, ?, ?)`,
			pageID, wsID, parentID, title, icon, maxPos+1, user.ID, user.ID, now, now,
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

	page, err := db.SelectOne[models.Page](r, "select * from pages where id = ?", pageID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"page": page}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	pageID := r.PathValue("pageId")
	if _, err := uuid.Parse(pageID); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	page, err := db.SelectOne[models.Page](r, "select * from pages where id = ?", pageID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditWorkspace(page.WorkspaceID)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[UpdatePageForm]()
	if err != nil {
		return web.Fail(err)
	}

	title := page.Title
	if form.Title.Present {
		t := ""
		if form.Title.Value != nil {
			t = strings.TrimSpace(*form.Title.Value)
		}
		if t == "" {
			t = "Untitled"
		}
		if len(t) > 255 {
			t = t[:255]
		}
		title = t
	}

	icon := page.Icon
	if form.Icon.Present {
		icon = form.Icon.Value
	}

	cover := page.CoverColor
	if form.CoverColor.Present {
		cover = form.CoverColor.Value
	}

	parentID := page.ParentID
	if form.ParentID.Present {
		if form.ParentID.Value != nil && *form.ParentID.Value == page.ID {
			return web.Invalid("parent_id", "A page cannot be its own parent.")
		}
		parentID = form.ParentID.Value
	}

	isFavorite := page.IsFavorite
	if form.IsFavorite.Present {
		isFavorite = form.IsFavorite.Value
	}

	isArchived := page.IsArchived
	archivedAt := page.ArchivedAt
	if form.IsArchived.Present {
		isArchived = form.IsArchived.Value
		if isArchived {
			now := time.Now().UTC()
			archivedAt = &now
		} else {
			archivedAt = nil
		}
	}

	if _, err := db.Exec(
		r,
		`update pages
		 set title = ?, icon = ?, cover_color = ?, parent_id = ?, is_favorite = ?, is_archived = ?, archived_at = ?, updated_by = ?, updated_at = now()
		 where id = ?`,
		title, icon, cover, parentID, isFavorite, isArchived, archivedAt, user.ID, page.ID,
	); err != nil {
		return web.Fail(err)
	}

	updated, err := db.SelectOne[models.Page](r, "select * from pages where id = ?", page.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"page": updated})
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	pageID := r.PathValue("pageId")
	if _, err := uuid.Parse(pageID); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	page, err := db.SelectOne[models.Page](r, "select * from pages where id = ?", pageID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditWorkspace(page.WorkspaceID)); err != nil {
		return web.Fail(err)
	}

	if page.IsArchived {
		if _, err := db.Exec(r, "delete from pages where id = ?", page.ID); err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"deleted": true})
	}

	if _, err := db.Exec(
		r,
		"update pages set is_archived = true, archived_at = now(), updated_by = ?, updated_at = now() where id = ?",
		user.ID, page.ID,
	); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"archived": true})
}
