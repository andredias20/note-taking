package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"

	"app/models"
)

func (s *Server) listResources(ctx context.Context, p *Principal) ([]ResourceDefinition, *RPCError) {
	resources := []ResourceDefinition{}
	if p.HasScope("workspaces:read") {
		resources = append(resources, ResourceDefinition{
			URI:         "note://workspaces",
			Name:        "Accessible Workspaces",
			Description: "JSON list of workspaces accessible with this integration token.",
			MimeType:    "application/json",
		})
	}

	if p.HasScope("pages:read") {
		pages, err := s.store.ListRecentAccessiblePages(ctx, p.UserID, p.WorkspaceID, 25)
		if err != nil {
			return nil, &RPCError{Code: ErrCodeInternal, Message: "failed to list pages"}
		}
		for _, page := range pages {
			resources = append(resources, ResourceDefinition{
				URI:         "note://pages/" + page.ID,
				Name:        page.Title,
				Description: "Markdown content for page " + page.Title,
				MimeType:    "text/markdown",
			})
		}
	}

	return resources, nil
}

func (s *Server) readResource(ctx context.Context, p *Principal, ip string, params ResourceReadParams) ([]ResourceContent, *RPCError) {
	uri := strings.TrimSpace(params.URI)
	var auditWS *string

	logAudit := func(status string) {
		s.store.RecordAuditLog(ctx, AuditEntry{
			TokenID:     p.TokenID,
			UserID:      p.UserID,
			WorkspaceID: auditWS,
			Method:      "resources/read",
			ToolName:    &uri,
			Status:      status,
			IPAddress:   ip,
		})
	}

	if uri == "note://workspaces" {
		if !p.HasScope("workspaces:read") {
			logAudit("denied")
			return nil, &RPCError{Code: ErrCodeForbidden, Message: "token lacks workspaces:read scope"}
		}
		list, err := s.store.ListWorkspaces(ctx, p.UserID, p.WorkspaceID)
		if err != nil {
			logAudit("error")
			return nil, &RPCError{Code: ErrCodeInternal, Message: "failed to list workspaces"}
		}
		b, _ := json.MarshalIndent(list, "", "  ")
		logAudit("ok")
		return []ResourceContent{{
			URI:      uri,
			MimeType: "application/json",
			Text:     string(b),
		}}, nil
	}

	if pageID, ok := strings.CutPrefix(uri, "note://pages/"); ok {
		if !p.HasScope("pages:read") {
			logAudit("denied")
			return nil, &RPCError{Code: ErrCodeForbidden, Message: "token lacks pages:read scope"}
		}
		if uuid.Validate(pageID) != nil {
			logAudit("error")
			return nil, &RPCError{Code: ErrCodeInvalidParams, Message: "invalid page UUID in resource URI"}
		}
		page, blocks, err := s.store.GetPageWithBlocks(ctx, pageID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				logAudit("error")
				return nil, &RPCError{Code: ErrCodeNotFound, Message: "page not found"}
			}
			logAudit("error")
			return nil, &RPCError{Code: ErrCodeInternal, Message: "failed to load page"}
		}
		auditWS = &page.WorkspaceID
		if !p.AllowsWorkspace(page.WorkspaceID) {
			logAudit("denied")
			return nil, &RPCError{Code: ErrCodeForbidden, Message: "token is restricted to a different workspace"}
		}
		role, err := s.store.GetWorkspaceRole(ctx, page.WorkspaceID, p.UserID)
		if err != nil || !models.CanViewRole(role) {
			logAudit("denied")
			return nil, &RPCError{Code: ErrCodeForbidden, Message: "not a member of this workspace"}
		}
		logAudit("ok")
		return []ResourceContent{{
			URI:      uri,
			MimeType: "text/markdown",
			Text:     RenderPageMarkdown(page, blocks),
		}}, nil
	}

	logAudit("error")
	return nil, &RPCError{Code: ErrCodeNotFound, Message: "unknown resource URI: " + uri}
}
