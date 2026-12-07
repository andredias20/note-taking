package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"app/models"
)

type mockStore struct {
	workspaces map[string]models.WorkspaceSummary
	roles      map[string]string // key: wsID:userID
	pages      map[string]*models.Page
	blocks     map[string][]models.Block
	audits     []AuditEntry
}

func newMockStore() *mockStore {
	wsID := uuid.NewString()
	pageID := uuid.NewString()
	icon := "📄"
	return &mockStore{
		workspaces: map[string]models.WorkspaceSummary{
			wsID: {ID: wsID, Name: "Acme Notes", Slug: "acme-notes", Icon: "📝", Role: "owner"},
		},
		roles: map[string]string{
			wsID + ":1": "owner",
			wsID + ":2": "viewer",
		},
		pages: map[string]*models.Page{
			pageID: {
				ID:          pageID,
				WorkspaceID: wsID,
				Title:       "Roadmap",
				Icon:        &icon,
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
		},
		blocks: map[string][]models.Block{
			pageID: {
				{ID: uuid.NewString(), PageID: pageID, Type: "heading_1", Content: "Q4 Goals", Properties: json.RawMessage(`{}`), Position: 0},
				{ID: uuid.NewString(), PageID: pageID, Type: "todo", Content: "Ship MCP", Properties: json.RawMessage(`{"checked":true}`), Position: 1},
			},
		},
	}
}

func (m *mockStore) AuthenticateToken(_ context.Context, _ string) (*Principal, error) {
	return nil, ErrUnauthorized
}

func (m *mockStore) ListWorkspaces(_ context.Context, _ int64, restricted *string) ([]models.WorkspaceSummary, error) {
	out := make([]models.WorkspaceSummary, 0, len(m.workspaces))
	for _, ws := range m.workspaces {
		if restricted != nil && *restricted != "" && ws.ID != *restricted {
			continue
		}
		out = append(out, ws)
	}
	return out, nil
}

func (m *mockStore) GetWorkspaceRole(_ context.Context, wsID string, userID int64) (string, error) {
	key := wsID + ":" + string(rune('0'+userID))
	return m.roles[key], nil
}

func (m *mockStore) ListPages(_ context.Context, wsID string, _ *string, _ bool) ([]models.PageSummary, error) {
	var out []models.PageSummary
	for _, p := range m.pages {
		if p.WorkspaceID == wsID {
			out = append(out, models.PageSummary{ID: p.ID, Title: p.Title, Icon: p.Icon})
		}
	}
	return out, nil
}

func (m *mockStore) ListRecentAccessiblePages(_ context.Context, _ int64, _ *string, _ int) ([]models.Page, error) {
	var out []models.Page
	for _, p := range m.pages {
		out = append(out, *p)
	}
	return out, nil
}

func (m *mockStore) SearchPages(_ context.Context, _ int64, _ *string, _ *string, _ string, _ int) ([]SearchHit, error) {
	var out []SearchHit
	for _, p := range m.pages {
		out = append(out, SearchHit{PageID: p.ID, WorkspaceID: p.WorkspaceID, Title: p.Title})
	}
	return out, nil
}

func (m *mockStore) GetPageWithBlocks(_ context.Context, pageID string) (*models.Page, []models.Block, error) {
	p, ok := m.pages[pageID]
	if !ok {
		return nil, nil, ErrNotFound
	}
	return p, m.blocks[pageID], nil
}

func (m *mockStore) CreatePage(_ context.Context, in CreatePageInput) (*models.Page, []models.Block, error) {
	id := uuid.NewString()
	icon := in.Icon
	if icon == "" {
		icon = "📄"
	}
	p := &models.Page{ID: id, WorkspaceID: in.WorkspaceID, Title: in.Title, Icon: &icon}
	m.pages[id] = p
	var blks []models.Block
	for i, d := range in.Blocks {
		blks = append(blks, models.Block{ID: uuid.NewString(), PageID: id, Type: d.Type, Content: d.Content, Position: i})
	}
	m.blocks[id] = blks
	return p, blks, nil
}

func (m *mockStore) UpdatePage(_ context.Context, pageID string, patch UpdatePagePatch) (*models.Page, error) {
	p, ok := m.pages[pageID]
	if !ok {
		return nil, ErrNotFound
	}
	if patch.Title != nil {
		p.Title = *patch.Title
	}
	return p, nil
}

func (m *mockStore) ArchivePage(_ context.Context, pageID string, _ int64) error {
	p, ok := m.pages[pageID]
	if !ok {
		return ErrNotFound
	}
	p.IsArchived = true
	return nil
}

func (m *mockStore) AppendBlocks(_ context.Context, pageID string, _ int64, drafts []BlockDraft) ([]models.Block, error) {
	var added []models.Block
	for _, d := range drafts {
		b := models.Block{ID: uuid.NewString(), PageID: pageID, Type: d.Type, Content: d.Content}
		m.blocks[pageID] = append(m.blocks[pageID], b)
		added = append(added, b)
	}
	return added, nil
}

func (m *mockStore) GetBlockWorkspace(_ context.Context, _ string) (string, string, error) {
	return "", "", ErrNotFound
}

func (m *mockStore) UpdateBlock(_ context.Context, _ string, _ int64, _ UpdateBlockPatch) (*models.Block, error) {
	return nil, ErrNotFound
}

func (m *mockStore) DeleteBlock(_ context.Context, _ string, _ int64) error {
	return ErrNotFound
}

func (m *mockStore) RecordAuditLog(_ context.Context, entry AuditEntry) {
	m.audits = append(m.audits, entry)
}

func TestExtractBearerToken(t *testing.T) {
	tok, ok := ExtractBearerToken("Bearer ntk_abc123")
	if !ok || tok != "ntk_abc123" {
		t.Fatalf("expected valid token, got %q (%v)", tok, ok)
	}
	if _, ok := ExtractBearerToken("Basic xyz"); ok {
		t.Fatal("expected non-bearer header to fail")
	}
}

func TestInitializeAndToolsList(t *testing.T) {
	srv := NewServer(newMockStore())
	p := &Principal{TokenID: "tok-1", UserID: 1, Scopes: map[string]bool{"workspaces:read": true}}

	resp, status := srv.Dispatch(context.Background(), p, "127.0.0.1", RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "initialize",
		Params:  json.RawMessage(`{"protocolVersion":"2025-03-26"}`),
	})
	if status != http.StatusOK || resp.Error != nil {
		t.Fatalf("initialize failed: status=%d err=%+v", status, resp.Error)
	}

	resp, status = srv.Dispatch(context.Background(), p, "127.0.0.1", RPCRequest{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "tools/list",
	})
	if status != http.StatusOK || resp.Error != nil {
		t.Fatalf("tools/list failed: status=%d err=%+v", status, resp.Error)
	}
}

func TestToolPermissionsAndAuditLogging(t *testing.T) {
	st := newMockStore()
	srv := NewServer(st)

	var wsID, pageID string
	for id := range st.workspaces {
		wsID = id
	}
	for id := range st.pages {
		pageID = id
	}

	// 1. Missing scope denied
	readOnly := &Principal{
		TokenID: "tok-ro",
		UserID:  1,
		Scopes:  map[string]bool{"pages:read": true},
	}
	args, _ := json.Marshal(map[string]any{"workspace_id": wsID, "title": "Blocked"})
	params, _ := json.Marshal(ToolCallParams{Name: "create_page", Arguments: args})
	resp, _ := srv.Dispatch(context.Background(), readOnly, "10.0.0.1", RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage(`3`), Method: "tools/call", Params: params,
	})
	if resp.Error == nil || resp.Error.Code != ErrCodeForbidden {
		t.Fatalf("expected forbidden for missing pages:write scope, got %+v", resp)
	}

	// 2. Viewer role denied on write even with pages:write scope
	viewer := &Principal{
		TokenID: "tok-viewer",
		UserID:  2,
		Scopes:  map[string]bool{"pages:write": true, "pages:read": true},
	}
	resp, _ = srv.Dispatch(context.Background(), viewer, "10.0.0.2", RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage(`4`), Method: "tools/call", Params: params,
	})
	if resp.Error == nil || resp.Error.Code != ErrCodeForbidden {
		t.Fatalf("expected forbidden for viewer writing page, got %+v", resp)
	}

	// 3. Owner reads page markdown successfully
	owner := &Principal{
		TokenID: "tok-owner",
		UserID:  1,
		Scopes:  map[string]bool{"workspaces:read": true, "pages:read": true, "pages:write": true, "blocks:write": true},
	}
	getArgs, _ := json.Marshal(map[string]any{"page_id": pageID})
	getParams, _ := json.Marshal(ToolCallParams{Name: "get_page", Arguments: getArgs})
	resp, _ = srv.Dispatch(context.Background(), owner, "10.0.0.3", RPCRequest{
		JSONRPC: "2.0", ID: json.RawMessage(`5`), Method: "tools/call", Params: getParams,
	})
	if resp.Error != nil {
		t.Fatalf("expected owner get_page to succeed, got %+v", resp.Error)
	}

	// 4. Verify audit entries recorded
	if len(st.audits) != 3 {
		t.Fatalf("expected 3 audit log entries, got %d", len(st.audits))
	}
	if st.audits[0].Status != "denied" || st.audits[1].Status != "denied" || st.audits[2].Status != "ok" {
		t.Fatalf("unexpected audit statuses: %+v", st.audits)
	}
}
