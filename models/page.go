package models

import (
	"encoding/json"
	"time"
)

type Page struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	ParentID    *string    `json:"parent_id"`
	Title       string     `json:"title"`
	Icon        *string    `json:"icon"`
	CoverColor  *string    `json:"cover_color"`
	Position    int        `json:"position"`
	IsFavorite  bool       `json:"is_favorite"`
	IsArchived  bool       `json:"is_archived"`
	ArchivedAt  *time.Time `json:"archived_at"`
	CreatedBy   *int64     `json:"created_by"`
	UpdatedBy   *int64     `json:"updated_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type PageSummary struct {
	ID         string  `json:"id"`
	ParentID   *string `json:"parent_id"`
	Title      string  `json:"title"`
	Icon       *string `json:"icon"`
	IsFavorite bool    `json:"is_favorite"`
	IsArchived bool    `json:"is_archived"`
	Position   int     `json:"position"`
}

type Block struct {
	ID         string          `json:"id"`
	PageID     string          `json:"page_id"`
	Type       string          `json:"type"`
	Content    string          `json:"content"`
	Properties json.RawMessage `json:"properties"`
	Position   int             `json:"position"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

var validBlockTypes = map[string]bool{
	"paragraph":     true,
	"heading_1":     true,
	"heading_2":     true,
	"heading_3":     true,
	"bullet_list":   true,
	"numbered_list": true,
	"todo":          true,
	"quote":         true,
	"callout":       true,
	"code":          true,
	"divider":       true,
	"toggle":        true,
}

func IsValidBlockType(t string) bool {
	return validBlockTypes[t]
}
