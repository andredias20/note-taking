package blocks

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

type BlockInput struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Content    string         `json:"content"`
	Properties map[string]any `json:"properties"`
}

type SyncBlocksRequest struct {
	Blocks []BlockInput `json:"blocks"`
}

func Sync(r *web.Request) *web.Response {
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

	// Use r.JSON so code block indentation, empty strings, and properties maps are preserved verbatim.
	payload, err := r.JSON[SyncBlocksRequest]()
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now().UTC()

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "delete from blocks where page_id = ?", page.ID); err != nil {
			return err
		}

		seenIDs := make(map[string]bool, len(payload.Blocks))
		for idx, item := range payload.Blocks {
			bType := item.Type
			if !models.IsValidBlockType(bType) {
				bType = "paragraph"
			}

			blkID := item.ID
			if _, err := uuid.Parse(blkID); err != nil || seenIDs[blkID] {
				blkID = uuid.NewString()
			}
			seenIDs[blkID] = true

			props := "{}"
			if item.Properties != nil {
				if raw, err := json.Marshal(item.Properties); err == nil {
					props = string(raw)
				}
			}

			if _, err := db.Exec(
				ctx,
				`insert into blocks (id, page_id, type, content, properties, position, created_at, updated_at)
				 values (?, ?, ?, ?, ?::jsonb, ?, ?, ?)`,
				blkID, page.ID, bType, item.Content, props, idx, now, now,
			); err != nil {
				return err
			}
		}

		_, err := db.Exec(
			ctx,
			"update pages set updated_by = ?, updated_at = ? where id = ?",
			user.ID, now, page.ID,
		)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	saved, err := db.Select[models.Block](
		r,
		"select * from blocks where page_id = ? order by position asc",
		page.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"blocks":     saved,
		"updated_at": now,
	})
}
