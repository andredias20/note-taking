package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"app/models"
)

func toolDefinitions() []ToolDefinition {
	blockSchema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"type": map[string]any{
				"type": "string",
				"enum": []string{
					"paragraph", "heading_1", "heading_2", "heading_3",
					"bullet_list", "numbered_list", "todo", "quote",
					"callout", "code", "divider", "toggle",
				},
			},
			"content":    map[string]any{"type": "string"},
			"properties": map[string]any{"type": "object"},
		},
		"required": []string{"type", "content"},
	}

	return []ToolDefinition{
		{
			Name:        "list_workspaces",
			Description: "List workspaces the authenticated user has access to.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "list_pages",
			Description: "List pages in a workspace, optionally filtered by parent_id.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"workspace_id":     map[string]any{"type": "string", "description": "Workspace UUID"},
					"parent_id":        map[string]any{"type": "string", "description": "Optional parent page UUID"},
					"include_archived": map[string]any{"type": "boolean"},
				},
				"required": []string{"workspace_id"},
			},
		},
		{
			Name:        "search_pages",
			Description: "Search across accessible page titles and block content.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":        map[string]any{"type": "string", "description": "Search text"},
					"workspace_id": map[string]any{"type": "string", "description": "Optional workspace UUID filter"},
					"limit":        map[string]any{"type": "integer"},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "get_page",
			Description: "Fetch a page's metadata, structured blocks, and markdown summary.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"page_id": map[string]any{"type": "string", "description": "Page UUID"},
				},
				"required": []string{"page_id"},
			},
		},
		{
			Name:        "create_page",
			Description: "Create a new page with optional initial blocks in a workspace.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"workspace_id": map[string]any{"type": "string"},
					"title":        map[string]any{"type": "string"},
					"parent_id":    map[string]any{"type": "string"},
					"icon":         map[string]any{"type": "string"},
					"blocks":       map[string]any{"type": "array", "items": blockSchema},
				},
				"required": []string{"workspace_id", "title"},
			},
		},
		{
			Name:        "update_page",
			Description: "Update a page's title, icon, parent, favorite, or archived state.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"page_id":     map[string]any{"type": "string"},
					"title":       map[string]any{"type": "string"},
					"icon":        map[string]any{"type": "string"},
					"parent_id":   map[string]any{"type": "string"},
					"is_favorite": map[string]any{"type": "boolean"},
					"is_archived": map[string]any{"type": "boolean"},
				},
				"required": []string{"page_id"},
			},
		},
		{
			Name:        "delete_page",
			Description: "Archive (move to trash) a page.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"page_id": map[string]any{"type": "string"},
				},
				"required": []string{"page_id"},
			},
		},
		{
			Name:        "append_blocks",
			Description: "Append one or more typed blocks to the end of a page.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"page_id": map[string]any{"type": "string"},
					"blocks":  map[string]any{"type": "array", "items": blockSchema},
				},
				"required": []string{"page_id", "blocks"},
			},
		},
		{
			Name:        "update_block",
			Description: "Update an existing block's type, content, or properties.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"block_id":   map[string]any{"type": "string"},
					"type":       map[string]any{"type": "string"},
					"content":    map[string]any{"type": "string"},
					"properties": map[string]any{"type": "object"},
				},
				"required": []string{"block_id"},
			},
		},
		{
			Name:        "delete_block",
			Description: "Delete a single block from a page.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"block_id": map[string]any{"type": "string"},
				},
				"required": []string{"block_id"},
			},
		},
	}
}

func (s *Server) callTool(ctx context.Context, p *Principal, ip string, params ToolCallParams) (ToolCallResult, *RPCError) {
	toolName := params.Name
	var auditWS *string

	logAudit := func(status string) {
		s.store.RecordAuditLog(ctx, AuditEntry{
			TokenID:     p.TokenID,
			UserID:      p.UserID,
			WorkspaceID: auditWS,
			Method:      "tools/call",
			ToolName:    &toolName,
			Status:      status,
			IPAddress:   ip,
		})
	}

	requireScope := func(scope string) *RPCError {
		if !p.HasScope(scope) {
			logAudit("denied")
			return &RPCError{Code: ErrCodeForbidden, Message: "token lacks required scope: " + scope}
		}
		return nil
	}

	requireWorkspaceAccess := func(wsID string, write bool) *RPCError {
		auditWS = &wsID
		if !p.AllowsWorkspace(wsID) {
			logAudit("denied")
			return &RPCError{Code: ErrCodeForbidden, Message: "token is restricted to a different workspace"}
		}
		role, err := s.store.GetWorkspaceRole(ctx, wsID, p.UserID)
		if err != nil {
			logAudit("error")
			return &RPCError{Code: ErrCodeInternal, Message: "failed to verify workspace membership"}
		}
		if write && !models.CanEditRole(role) {
			logAudit("denied")
			return &RPCError{Code: ErrCodeForbidden, Message: "editor or owner role required in this workspace"}
		}
		if !write && !models.CanViewRole(role) {
			logAudit("denied")
			return &RPCError{Code: ErrCodeForbidden, Message: "not a member of this workspace"}
		}
		return nil
	}

	switch toolName {
	case "list_workspaces":
		if rpcErr := requireScope("workspaces:read"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		list, err := s.store.ListWorkspaces(ctx, p.UserID, p.WorkspaceID)
		if err != nil {
			logAudit("error")
			return toolError("failed to list workspaces: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"workspaces": list}), nil

	case "list_pages":
		if rpcErr := requireScope("pages:read"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			WorkspaceID     string  `json:"workspace_id"`
			ParentID        *string `json:"parent_id"`
			IncludeArchived bool    `json:"include_archived"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || uuid.Validate(args.WorkspaceID) != nil {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "valid workspace_id UUID is required"}
		}
		if rpcErr := requireWorkspaceAccess(args.WorkspaceID, false); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		pages, err := s.store.ListPages(ctx, args.WorkspaceID, args.ParentID, args.IncludeArchived)
		if err != nil {
			logAudit("error")
			return toolError("failed to list pages: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"pages": pages}), nil

	case "search_pages":
		if rpcErr := requireScope("pages:read"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			Query       string  `json:"query"`
			WorkspaceID *string `json:"workspace_id"`
			Limit       int     `json:"limit"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || strings.TrimSpace(args.Query) == "" {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "query is required"}
		}
		if args.WorkspaceID != nil && *args.WorkspaceID != "" {
			if uuid.Validate(*args.WorkspaceID) != nil {
				return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "invalid workspace_id UUID"}
			}
			if rpcErr := requireWorkspaceAccess(*args.WorkspaceID, false); rpcErr != nil {
				return ToolCallResult{}, rpcErr
			}
		}
		hits, err := s.store.SearchPages(ctx, p.UserID, p.WorkspaceID, args.WorkspaceID, args.Query, args.Limit)
		if err != nil {
			logAudit("error")
			return toolError("search failed: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"results": hits}), nil

	case "get_page":
		if rpcErr := requireScope("pages:read"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			PageID string `json:"page_id"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || uuid.Validate(args.PageID) != nil {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "valid page_id UUID is required"}
		}
		page, blocks, err := s.store.GetPageWithBlocks(ctx, args.PageID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				logAudit("error")
				return ToolCallResult{}, &RPCError{Code: ErrCodeNotFound, Message: "page not found"}
			}
			logAudit("error")
			return toolError(err.Error()), nil
		}
		if rpcErr := requireWorkspaceAccess(page.WorkspaceID, false); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		logAudit("ok")
		return toolJSON(map[string]any{
			"page":     page,
			"blocks":   blocks,
			"markdown": RenderPageMarkdown(page, blocks),
		}), nil

	case "create_page":
		if rpcErr := requireScope("pages:write"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			WorkspaceID string       `json:"workspace_id"`
			Title       string       `json:"title"`
			ParentID    *string      `json:"parent_id"`
			Icon        string       `json:"icon"`
			Blocks      []BlockDraft `json:"blocks"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || uuid.Validate(args.WorkspaceID) != nil || strings.TrimSpace(args.Title) == "" {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "valid workspace_id and title are required"}
		}
		if rpcErr := requireWorkspaceAccess(args.WorkspaceID, true); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		page, blocks, err := s.store.CreatePage(ctx, CreatePageInput{
			WorkspaceID: args.WorkspaceID,
			ParentID:    args.ParentID,
			Title:       args.Title,
			Icon:        args.Icon,
			UserID:      p.UserID,
			Blocks:      args.Blocks,
		})
		if err != nil {
			logAudit("error")
			return toolError("failed to create page: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"page": page, "blocks": blocks}), nil

	case "update_page":
		if rpcErr := requireScope("pages:write"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			PageID     string  `json:"page_id"`
			Title      *string `json:"title"`
			Icon       *string `json:"icon"`
			ParentID   *string `json:"parent_id"`
			IsFavorite *bool   `json:"is_favorite"`
			IsArchived *bool   `json:"is_archived"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || uuid.Validate(args.PageID) != nil {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "valid page_id UUID is required"}
		}
		page, _, err := s.store.GetPageWithBlocks(ctx, args.PageID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				logAudit("error")
				return ToolCallResult{}, &RPCError{Code: ErrCodeNotFound, Message: "page not found"}
			}
			logAudit("error")
			return toolError(err.Error()), nil
		}
		if rpcErr := requireWorkspaceAccess(page.WorkspaceID, true); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		updated, err := s.store.UpdatePage(ctx, args.PageID, UpdatePagePatch{
			Title:      args.Title,
			Icon:       args.Icon,
			ParentID:   args.ParentID,
			IsFavorite: args.IsFavorite,
			IsArchived: args.IsArchived,
			UserID:     p.UserID,
		})
		if err != nil {
			logAudit("error")
			return toolError("failed to update page: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"page": updated}), nil

	case "delete_page":
		if rpcErr := requireScope("pages:write"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			PageID string `json:"page_id"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || uuid.Validate(args.PageID) != nil {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "valid page_id UUID is required"}
		}
		page, _, err := s.store.GetPageWithBlocks(ctx, args.PageID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				logAudit("error")
				return ToolCallResult{}, &RPCError{Code: ErrCodeNotFound, Message: "page not found"}
			}
			logAudit("error")
			return toolError(err.Error()), nil
		}
		if rpcErr := requireWorkspaceAccess(page.WorkspaceID, true); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		if err := s.store.ArchivePage(ctx, args.PageID, p.UserID); err != nil {
			logAudit("error")
			return toolError("failed to archive page: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"archived": true, "page_id": args.PageID}), nil

	case "append_blocks":
		if rpcErr := requireScope("blocks:write"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			PageID string       `json:"page_id"`
			Blocks []BlockDraft `json:"blocks"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || uuid.Validate(args.PageID) != nil || len(args.Blocks) == 0 {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "valid page_id and non-empty blocks array are required"}
		}
		page, _, err := s.store.GetPageWithBlocks(ctx, args.PageID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				logAudit("error")
				return ToolCallResult{}, &RPCError{Code: ErrCodeNotFound, Message: "page not found"}
			}
			logAudit("error")
			return toolError(err.Error()), nil
		}
		if rpcErr := requireWorkspaceAccess(page.WorkspaceID, true); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		created, err := s.store.AppendBlocks(ctx, args.PageID, p.UserID, args.Blocks)
		if err != nil {
			logAudit("error")
			return toolError("failed to append blocks: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"blocks": created}), nil

	case "update_block":
		if rpcErr := requireScope("blocks:write"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			BlockID    string          `json:"block_id"`
			Type       *string         `json:"type"`
			Content    *string         `json:"content"`
			Properties json.RawMessage `json:"properties"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || uuid.Validate(args.BlockID) != nil {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "valid block_id UUID is required"}
		}
		_, wsID, err := s.store.GetBlockWorkspace(ctx, args.BlockID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				logAudit("error")
				return ToolCallResult{}, &RPCError{Code: ErrCodeNotFound, Message: "block not found"}
			}
			logAudit("error")
			return toolError(err.Error()), nil
		}
		if rpcErr := requireWorkspaceAccess(wsID, true); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		updated, err := s.store.UpdateBlock(ctx, args.BlockID, p.UserID, UpdateBlockPatch{
			Type:       args.Type,
			Content:    args.Content,
			Properties: args.Properties,
		})
		if err != nil {
			logAudit("error")
			return toolError("failed to update block: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"block": updated}), nil

	case "delete_block":
		if rpcErr := requireScope("blocks:write"); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		var args struct {
			BlockID string `json:"block_id"`
		}
		if err := json.Unmarshal(params.Arguments, &args); err != nil || uuid.Validate(args.BlockID) != nil {
			logAudit("error")
			return ToolCallResult{}, &RPCError{Code: ErrCodeInvalidParams, Message: "valid block_id UUID is required"}
		}
		_, wsID, err := s.store.GetBlockWorkspace(ctx, args.BlockID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				logAudit("error")
				return ToolCallResult{}, &RPCError{Code: ErrCodeNotFound, Message: "block not found"}
			}
			logAudit("error")
			return toolError(err.Error()), nil
		}
		if rpcErr := requireWorkspaceAccess(wsID, true); rpcErr != nil {
			return ToolCallResult{}, rpcErr
		}
		if err := s.store.DeleteBlock(ctx, args.BlockID, p.UserID); err != nil {
			logAudit("error")
			return toolError("failed to delete block: " + err.Error()), nil
		}
		logAudit("ok")
		return toolJSON(map[string]any{"deleted": true, "block_id": args.BlockID}), nil

	default:
		logAudit("error")
		return ToolCallResult{}, &RPCError{Code: ErrCodeMethodNotFound, Message: "unknown tool: " + toolName}
	}
}

func RenderPageMarkdown(page *models.Page, blocks []models.Block) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(page.Title)
	b.WriteString("\n\n")

	numIdx := 0
	for _, blk := range blocks {
		if blk.Type != "numbered_list" {
			numIdx = 0
		}
		switch blk.Type {
		case "heading_1":
			b.WriteString("# " + blk.Content + "\n\n")
		case "heading_2":
			b.WriteString("## " + blk.Content + "\n\n")
		case "heading_3":
			b.WriteString("### " + blk.Content + "\n\n")
		case "bullet_list":
			b.WriteString("- " + blk.Content + "\n")
		case "numbered_list":
			numIdx++
			b.WriteString(fmt.Sprintf("%d. %s\n", numIdx, blk.Content))
		case "todo":
			var props struct {
				Checked bool `json:"checked"`
			}
			_ = json.Unmarshal(blk.Properties, &props)
			box := "[ ]"
			if props.Checked {
				box = "[x]"
			}
			b.WriteString(fmt.Sprintf("- %s %s\n", box, blk.Content))
		case "quote":
			b.WriteString("> " + blk.Content + "\n\n")
		case "callout":
			b.WriteString("> **Note:** " + blk.Content + "\n\n")
		case "code":
			var props struct {
				Language string `json:"language"`
			}
			_ = json.Unmarshal(blk.Properties, &props)
			b.WriteString("```" + props.Language + "\n" + blk.Content + "\n```\n\n")
		case "divider":
			b.WriteString("---\n\n")
		case "toggle":
			b.WriteString("- **" + blk.Content + "**\n")
		default:
			if blk.Content != "" {
				b.WriteString(blk.Content + "\n\n")
			}
		}
	}
	return strings.TrimSpace(b.String())
}

func toolJSON(v any) ToolCallResult {
	b, _ := json.MarshalIndent(v, "", "  ")
	return ToolCallResult{
		Content: []ToolContent{{Type: "text", Text: string(b)}},
	}
}

func toolError(msg string) ToolCallResult {
	return ToolCallResult{
		Content: []ToolContent{{Type: "text", Text: msg}},
		IsError: true,
	}
}
