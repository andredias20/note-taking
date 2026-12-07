package models

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

var AllMcpScopes = []string{
	"workspaces:read",
	"pages:read",
	"pages:write",
	"blocks:write",
}

var validMcpScopes = map[string]bool{
	"workspaces:read": true,
	"pages:read":      true,
	"pages:write":     true,
	"blocks:write":    true,
}

func IsValidMcpScope(scope string) bool {
	return validMcpScopes[scope]
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

type IntegrationToken struct {
	ID          string          `json:"id"`
	UserID      int64           `json:"user_id"`
	WorkspaceID *string         `json:"workspace_id"`
	Name        string          `json:"name"`
	TokenPrefix string          `json:"token_prefix"`
	TokenHash   string          `json:"-"`
	Scopes      json.RawMessage `json:"scopes"`
	LastUsedAt  *time.Time      `json:"last_used_at"`
	ExpiresAt   *time.Time      `json:"expires_at"`
	RevokedAt   *time.Time      `json:"revoked_at"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type IntegrationTokenView struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	TokenPrefix   string          `json:"token_prefix"`
	WorkspaceID   *string         `json:"workspace_id"`
	WorkspaceName *string         `json:"workspace_name"`
	Scopes        json.RawMessage `json:"scopes"`
	LastUsedAt    *time.Time      `json:"last_used_at"`
	ExpiresAt     *time.Time      `json:"expires_at"`
	RevokedAt     *time.Time      `json:"revoked_at"`
	CreatedAt     time.Time       `json:"created_at"`
}

type McpAuditLog struct {
	ID          string    `json:"id"`
	TokenID     *string   `json:"token_id"`
	UserID      *int64    `json:"user_id"`
	WorkspaceID *string   `json:"workspace_id"`
	Method      string    `json:"method"`
	ToolName    *string   `json:"tool_name"`
	Status      string    `json:"status"`
	IPAddress   *string   `json:"ip_address"`
	CreatedAt   time.Time `json:"created_at"`
}
