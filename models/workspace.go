package models

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

const (
	RoleOwner  = "owner"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

type Workspace struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Icon      string    `json:"icon"`
	OwnerID   int64     `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WorkspaceSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
	Icon string `json:"icon"`
	Role string `json:"role"`
}

type WorkspaceMember struct {
	ID          int64     `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	UserID      int64     `json:"user_id"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type WorkspaceMemberDetail struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

func IsValidRole(role string) bool {
	return role == RoleOwner || role == RoleEditor || role == RoleViewer
}

func CanViewRole(role string) bool {
	return IsValidRole(role)
}

func CanEditRole(role string) bool {
	return role == RoleOwner || role == RoleEditor
}

func CanManageRole(role string) bool {
	return role == RoleOwner
}

func WorkspaceRole(ctx context.Context, workspaceID string, userID int64) (string, error) {
	role, err := db.SelectOne[string](
		ctx,
		"select role from workspace_members where workspace_id = ? and user_id = ?",
		workspaceID, userID,
	)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return "", nil
		}
		return "", err
	}
	return role, nil
}

func UserWorkspaces(ctx context.Context, userID int64) ([]WorkspaceSummary, error) {
	return db.Select[WorkspaceSummary](
		ctx,
		`select w.id, w.name, w.slug, w.icon, wm.role
		 from workspaces w
		 join workspace_members wm on wm.workspace_id = w.id
		 where wm.user_id = ?
		 order by w.created_at asc`,
		userID,
	)
}

func ViewWorkspace(workspaceID string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, err := WorkspaceRole(ctx, workspaceID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(CanViewRole(role))
	}
}

func EditWorkspace(workspaceID string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, err := WorkspaceRole(ctx, workspaceID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(CanEditRole(role))
	}
}

func ManageWorkspace(workspaceID string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, err := WorkspaceRole(ctx, workspaceID, user.ID)
		if err != nil {
			return err
		}
		return auth.Allow(CanManageRole(role))
	}
}
