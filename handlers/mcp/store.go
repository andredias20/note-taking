package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/models"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("not found")
)

type BlockDraft struct {
	Type       string          `json:"type"`
	Content    string          `json:"content"`
	Properties json.RawMessage `json:"properties,omitempty"`
}

type CreatePageInput struct {
	WorkspaceID string
	ParentID    *string
	Title       string
	Icon        string
	UserID      int64
	Blocks      []BlockDraft
}

type UpdatePagePatch struct {
	Title      *string
	Icon       *string
	ParentID   *string
	IsFavorite *bool
	IsArchived *bool
	UserID     int64
}

type UpdateBlockPatch struct {
	Type       *string
	Content    *string
	Properties json.RawMessage
}

type SearchHit struct {
	PageID      string `json:"page_id"`
	WorkspaceID string `json:"workspace_id"`
	Title       string `json:"title"`
	Icon        string `json:"icon"`
	Snippet     string `json:"snippet"`
}

type AuditEntry struct {
	TokenID     string
	UserID      int64
	WorkspaceID *string
	Method      string
	ToolName    *string
	Status      string
	IPAddress   string
}

type Store interface {
	AuthenticateToken(ctx context.Context, tokenHash string) (*Principal, error)
	ListWorkspaces(ctx context.Context, userID int64, restrictedWorkspaceID *string) ([]models.WorkspaceSummary, error)
	GetWorkspaceRole(ctx context.Context, workspaceID string, userID int64) (string, error)
	ListPages(ctx context.Context, workspaceID string, parentID *string, includeArchived bool) ([]models.PageSummary, error)
	ListRecentAccessiblePages(ctx context.Context, userID int64, restrictedWorkspaceID *string, limit int) ([]models.Page, error)
	SearchPages(ctx context.Context, userID int64, restrictedWorkspaceID *string, workspaceID *string, query string, limit int) ([]SearchHit, error)
	GetPageWithBlocks(ctx context.Context, pageID string) (*models.Page, []models.Block, error)
	CreatePage(ctx context.Context, input CreatePageInput) (*models.Page, []models.Block, error)
	UpdatePage(ctx context.Context, pageID string, patch UpdatePagePatch) (*models.Page, error)
	ArchivePage(ctx context.Context, pageID string, userID int64) error
	AppendBlocks(ctx context.Context, pageID string, userID int64, blocks []BlockDraft) ([]models.Block, error)
	GetBlockWorkspace(ctx context.Context, blockID string) (pageID string, workspaceID string, err error)
	UpdateBlock(ctx context.Context, blockID string, userID int64, patch UpdateBlockPatch) (*models.Block, error)
	DeleteBlock(ctx context.Context, blockID string, userID int64) error
	RecordAuditLog(ctx context.Context, entry AuditEntry)
}

type DBStore struct{}

type tokenRow struct {
	ID          string          `db:"id"`
	UserID      int64           `db:"user_id"`
	UserEmail   string          `db:"user_email"`
	UserName    string          `db:"user_name"`
	WorkspaceID *string         `db:"workspace_id"`
	Scopes      json.RawMessage `db:"scopes"`
	ExpiresAt   *time.Time      `db:"expires_at"`
	RevokedAt   *time.Time      `db:"revoked_at"`
}

func (DBStore) AuthenticateToken(ctx context.Context, tokenHash string) (*Principal, error) {
	row, err := db.SelectOne[tokenRow](
		ctx,
		`select t.id, t.user_id, u.email as user_email, u.name as user_name,
		        t.workspace_id, t.scopes, t.expires_at, t.revoked_at
		 from integration_tokens t
		 join users u on u.id = t.user_id
		 where t.token_hash = ?`,
		tokenHash,
	)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil, ErrUnauthorized
		}
		return nil, err
	}

	if row.RevokedAt != nil {
		return nil, ErrUnauthorized
	}
	if row.ExpiresAt != nil && time.Now().UTC().After(*row.ExpiresAt) {
		return nil, ErrUnauthorized
	}

	var scopeList []string
	_ = json.Unmarshal(row.Scopes, &scopeList)
	scopes := make(map[string]bool, len(scopeList))
	for _, s := range scopeList {
		scopes[s] = true
	}

	_, _ = db.Exec(ctx, "update integration_tokens set last_used_at = now() where id = ?", row.ID)

	return &Principal{
		TokenID:     row.ID,
		UserID:      row.UserID,
		UserEmail:   row.UserEmail,
		UserName:    row.UserName,
		WorkspaceID: row.WorkspaceID,
		Scopes:      scopes,
	}, nil
}

func (DBStore) ListWorkspaces(ctx context.Context, userID int64, restrictedWorkspaceID *string) ([]models.WorkspaceSummary, error) {
	if restrictedWorkspaceID != nil && *restrictedWorkspaceID != "" {
		return db.Select[models.WorkspaceSummary](
			ctx,
			`select w.id, w.name, w.slug, w.icon, wm.role
			 from workspaces w
			 join workspace_members wm on wm.workspace_id = w.id
			 where wm.user_id = ? and w.id = ?
			 order by w.created_at asc`,
			userID, *restrictedWorkspaceID,
		)
	}
	return models.UserWorkspaces(ctx, userID)
}

func (DBStore) GetWorkspaceRole(ctx context.Context, workspaceID string, userID int64) (string, error) {
	return models.WorkspaceRole(ctx, workspaceID, userID)
}

func (DBStore) ListPages(ctx context.Context, workspaceID string, parentID *string, includeArchived bool) ([]models.PageSummary, error) {
	if parentID != nil && *parentID != "" {
		if includeArchived {
			return db.Select[models.PageSummary](
				ctx,
				`select id, parent_id, title, icon, is_favorite, is_archived, position
				 from pages where workspace_id = ? and parent_id = ?
				 order by position asc, created_at asc`,
				workspaceID, *parentID,
			)
		}
		return db.Select[models.PageSummary](
			ctx,
			`select id, parent_id, title, icon, is_favorite, is_archived, position
			 from pages where workspace_id = ? and parent_id = ? and is_archived = false
			 order by position asc, created_at asc`,
			workspaceID, *parentID,
		)
	}

	if includeArchived {
		return db.Select[models.PageSummary](
			ctx,
			`select id, parent_id, title, icon, is_favorite, is_archived, position
			 from pages where workspace_id = ?
			 order by position asc, created_at asc`,
			workspaceID,
		)
	}
	return db.Select[models.PageSummary](
		ctx,
		`select id, parent_id, title, icon, is_favorite, is_archived, position
		 from pages where workspace_id = ? and is_archived = false
		 order by position asc, created_at asc`,
		workspaceID,
	)
}

func (DBStore) ListRecentAccessiblePages(ctx context.Context, userID int64, restrictedWorkspaceID *string, limit int) ([]models.Page, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	if restrictedWorkspaceID != nil && *restrictedWorkspaceID != "" {
		return db.Select[models.Page](
			ctx,
			`select p.*
			 from pages p
			 join workspace_members wm on wm.workspace_id = p.workspace_id
			 where wm.user_id = ? and p.workspace_id = ? and p.is_archived = false
			 order by p.updated_at desc
			 limit ?`,
			userID, *restrictedWorkspaceID, limit,
		)
	}
	return db.Select[models.Page](
		ctx,
		`select p.*
		 from pages p
		 join workspace_members wm on wm.workspace_id = p.workspace_id
		 where wm.user_id = ? and p.is_archived = false
		 order by p.updated_at desc
		 limit ?`,
		userID, limit,
	)
}

func (DBStore) SearchPages(ctx context.Context, userID int64, restrictedWorkspaceID *string, workspaceID *string, query string, limit int) ([]SearchHit, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	pattern := "%" + strings.TrimSpace(query) + "%"
	targetWS := workspaceID
	if restrictedWorkspaceID != nil && *restrictedWorkspaceID != "" {
		targetWS = restrictedWorkspaceID
	}

	if targetWS != nil && *targetWS != "" {
		return db.Select[SearchHit](
			ctx,
			`select distinct on (p.id)
			   p.id as page_id,
			   p.workspace_id,
			   p.title,
			   coalesce(p.icon, '📄') as icon,
			   coalesce(substring(b.content from 1 for 160), '') as snippet
			 from pages p
			 join workspace_members wm on wm.workspace_id = p.workspace_id
			 left join blocks b on b.page_id = p.id and b.content ilike ?
			 where wm.user_id = ? and p.workspace_id = ? and p.is_archived = false
			   and (p.title ilike ? or b.id is not null)
			 order by p.id, p.updated_at desc
			 limit ?`,
			pattern, userID, *targetWS, pattern, limit,
		)
	}

	return db.Select[SearchHit](
		ctx,
		`select distinct on (p.id)
		   p.id as page_id,
		   p.workspace_id,
		   p.title,
		   coalesce(p.icon, '📄') as icon,
		   coalesce(substring(b.content from 1 for 160), '') as snippet
		 from pages p
		 join workspace_members wm on wm.workspace_id = p.workspace_id
		 left join blocks b on b.page_id = p.id and b.content ilike ?
		 where wm.user_id = ? and p.is_archived = false
		   and (p.title ilike ? or b.id is not null)
		 order by p.id, p.updated_at desc
		 limit ?`,
		pattern, userID, pattern, limit,
	)
}

func (DBStore) GetPageWithBlocks(ctx context.Context, pageID string) (*models.Page, []models.Block, error) {
	page, err := db.SelectOne[models.Page](ctx, "select * from pages where id = ?", pageID)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil, nil, ErrNotFound
		}
		return nil, nil, err
	}
	blocks, err := db.Select[models.Block](
		ctx,
		"select * from blocks where page_id = ? order by position asc, created_at asc",
		page.ID,
	)
	if err != nil {
		return nil, nil, err
	}
	return &page, blocks, nil
}

func (DBStore) CreatePage(ctx context.Context, input CreatePageInput) (*models.Page, []models.Block, error) {
	now := time.Now().UTC()
	pageID := uuid.NewString()
	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = "Untitled"
	}
	icon := strings.TrimSpace(input.Icon)
	if icon == "" {
		icon = "📄"
	}

	maxPos, err := db.SelectOne[int](ctx, "select coalesce(max(position), -1) from pages where workspace_id = ?", input.WorkspaceID)
	if err != nil {
		return nil, nil, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(
			ctx,
			`insert into pages (id, workspace_id, parent_id, title, icon, position, is_favorite, is_archived, created_by, updated_by, created_at, updated_at)
			 values (?, ?, ?, ?, ?, ?, false, false, ?, ?, ?, ?)`,
			pageID, input.WorkspaceID, input.ParentID, title, icon, maxPos+1, input.UserID, input.UserID, now, now,
		); err != nil {
			return err
		}

		drafts := input.Blocks
		if len(drafts) == 0 {
			drafts = []BlockDraft{{Type: "paragraph", Content: ""}}
		}
		for idx, blk := range drafts {
			bType := blk.Type
			if !models.IsValidBlockType(bType) {
				bType = "paragraph"
			}
			props := "{}"
			if len(blk.Properties) > 0 && json.Valid(blk.Properties) {
				props = string(blk.Properties)
			}
			if _, err := db.Exec(
				ctx,
				`insert into blocks (id, page_id, type, content, properties, position, created_at, updated_at)
				 values (?, ?, ?, ?, ?::jsonb, ?, ?, ?)`,
				uuid.NewString(), pageID, bType, blk.Content, props, idx, now, now,
			); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return (DBStore{}).GetPageWithBlocks(ctx, pageID)
}

func (DBStore) UpdatePage(ctx context.Context, pageID string, patch UpdatePagePatch) (*models.Page, error) {
	page, err := db.SelectOne[models.Page](ctx, "select * from pages where id = ?", pageID)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil, ErrNotFound
		}
		return nil, err
	}

	title := page.Title
	if patch.Title != nil && strings.TrimSpace(*patch.Title) != "" {
		title = strings.TrimSpace(*patch.Title)
	}
	icon := page.Icon
	if patch.Icon != nil {
		icon = patch.Icon
	}
	parentID := page.ParentID
	if patch.ParentID != nil {
		if *patch.ParentID == "" {
			parentID = nil
		} else {
			parentID = patch.ParentID
		}
	}
	isFav := page.IsFavorite
	if patch.IsFavorite != nil {
		isFav = *patch.IsFavorite
	}
	isArch := page.IsArchived
	archAt := page.ArchivedAt
	if patch.IsArchived != nil {
		isArch = *patch.IsArchived
		if isArch {
			now := time.Now().UTC()
			archAt = &now
		} else {
			archAt = nil
		}
	}

	if _, err := db.Exec(
		ctx,
		`update pages
		 set title = ?, icon = ?, parent_id = ?, is_favorite = ?, is_archived = ?, archived_at = ?, updated_by = ?, updated_at = now()
		 where id = ?`,
		title, icon, parentID, isFav, isArch, archAt, patch.UserID, page.ID,
	); err != nil {
		return nil, err
	}

	updated, err := db.SelectOne[models.Page](ctx, "select * from pages where id = ?", page.ID)
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (DBStore) ArchivePage(ctx context.Context, pageID string, userID int64) error {
	_, err := db.Exec(
		ctx,
		"update pages set is_archived = true, archived_at = now(), updated_by = ?, updated_at = now() where id = ?",
		userID, pageID,
	)
	return err
}

func (DBStore) AppendBlocks(ctx context.Context, pageID string, userID int64, blocks []BlockDraft) ([]models.Block, error) {
	now := time.Now().UTC()
	var created []models.Block

	err := db.Transaction(ctx, func(ctx context.Context) error {
		maxPos, err := db.SelectOne[int](ctx, "select coalesce(max(position), -1) from blocks where page_id = ?", pageID)
		if err != nil {
			return err
		}

		for i, blk := range blocks {
			bType := blk.Type
			if !models.IsValidBlockType(bType) {
				bType = "paragraph"
			}
			props := "{}"
			if len(blk.Properties) > 0 && json.Valid(blk.Properties) {
				props = string(blk.Properties)
			}
			id := uuid.NewString()
			pos := maxPos + 1 + i
			if _, err := db.Exec(
				ctx,
				`insert into blocks (id, page_id, type, content, properties, position, created_at, updated_at)
				 values (?, ?, ?, ?, ?::jsonb, ?, ?, ?)`,
				id, pageID, bType, blk.Content, props, pos, now, now,
			); err != nil {
				return err
			}
			created = append(created, models.Block{
				ID:         id,
				PageID:     pageID,
				Type:       bType,
				Content:    blk.Content,
				Properties: json.RawMessage(props),
				Position:   pos,
				CreatedAt:  now,
				UpdatedAt:  now,
			})
		}

		_, err = db.Exec(ctx, "update pages set updated_by = ?, updated_at = ? where id = ?", userID, now, pageID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (DBStore) GetBlockWorkspace(ctx context.Context, blockID string) (string, string, error) {
	type row struct {
		PageID      string `db:"page_id"`
		WorkspaceID string `db:"workspace_id"`
	}
	res, err := db.SelectOne[row](
		ctx,
		`select b.page_id, p.workspace_id
		 from blocks b
		 join pages p on p.id = b.page_id
		 where b.id = ?`,
		blockID,
	)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return "", "", ErrNotFound
		}
		return "", "", err
	}
	return res.PageID, res.WorkspaceID, nil
}

func (DBStore) UpdateBlock(ctx context.Context, blockID string, userID int64, patch UpdateBlockPatch) (*models.Block, error) {
	blk, err := db.SelectOne[models.Block](ctx, "select * from blocks where id = ?", blockID)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil, ErrNotFound
		}
		return nil, err
	}

	bType := blk.Type
	if patch.Type != nil && models.IsValidBlockType(*patch.Type) {
		bType = *patch.Type
	}
	content := blk.Content
	if patch.Content != nil {
		content = *patch.Content
	}
	props := string(blk.Properties)
	if len(patch.Properties) > 0 && json.Valid(patch.Properties) {
		props = string(patch.Properties)
	}
	if props == "" {
		props = "{}"
	}

	if _, err := db.Exec(
		ctx,
		"update blocks set type = ?, content = ?, properties = ?::jsonb, updated_at = now() where id = ?",
		bType, content, props, blk.ID,
	); err != nil {
		return nil, err
	}
	_, _ = db.Exec(ctx, "update pages set updated_by = ?, updated_at = now() where id = ?", userID, blk.PageID)

	updated, err := db.SelectOne[models.Block](ctx, "select * from blocks where id = ?", blk.ID)
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (DBStore) DeleteBlock(ctx context.Context, blockID string, userID int64) error {
	pageID, _, err := (DBStore{}).GetBlockWorkspace(ctx, blockID)
	if err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "delete from blocks where id = ?", blockID); err != nil {
		return err
	}
	_, _ = db.Exec(ctx, "update pages set updated_by = ?, updated_at = now() where id = ?", userID, pageID)
	return nil
}

func (DBStore) RecordAuditLog(ctx context.Context, entry AuditEntry) {
	var tokenID *string
	if entry.TokenID != "" {
		tokenID = &entry.TokenID
	}
	var userID *int64
	if entry.UserID > 0 {
		userID = &entry.UserID
	}
	var ip *string
	if entry.IPAddress != "" {
		ip = &entry.IPAddress
	}

	_, _ = db.Exec(
		ctx,
		`insert into mcp_audit_logs (id, token_id, user_id, workspace_id, method, tool_name, status, ip_address, created_at)
		 values (?, ?, ?, ?, ?, ?, ?, ?, now())`,
		uuid.NewString(), tokenID, userID, entry.WorkspaceID, entry.Method, entry.ToolName, entry.Status, ip,
	)
}
