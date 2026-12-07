package account

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfileForm struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

type UpdatePasswordForm struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *UpdatePasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	workspaces, err := models.UserWorkspaces(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	var activeWorkspace *models.WorkspaceSummary
	pages := []models.PageSummary{}
	if len(workspaces) > 0 {
		activeWorkspace = &workspaces[0]
		pages, err = db.Select[models.PageSummary](
			r,
			`select id, parent_id, title, icon, is_favorite, is_archived, position
			 from pages where workspace_id = ? order by position asc, created_at asc`,
			activeWorkspace.ID,
		)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Settings/Account", inertia.Props{
		"workspaces": workspaces,
		"workspace":  activeWorkspace,
		"pages":      pages,
	})
}

func UpdateProfile(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[UpdateProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Ensure email is unique excluding current user
	existing, err := db.SelectOne[int64](
		r,
		"select count(*) from users where email = ? and id <> ?",
		form.Email, user.ID,
	)
	if err != nil {
		return web.Fail(err)
	}
	if existing > 0 {
		return web.Invalid("email", "That email address is already in use.")
	}

	if _, err := db.Exec(
		r,
		"update users set name = ?, email = ?, updated_at = now() where id = ?",
		strings.TrimSpace(form.Name), form.Email, user.ID,
	); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Profile updated.")
	return web.Back()
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Password updated and other sessions signed out.")
	return web.Back()
}
