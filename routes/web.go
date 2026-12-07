package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	authhandlers "app/handlers/auth"
	"app/handlers/blocks"
	"app/handlers/integrations"
	"app/handlers/pages"
	"app/handlers/workspaces"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", workspaces.Home).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandlers.ShowLogin).Name("login")
		route.Post("/login", authhandlers.Login)
		route.Get("/register", authhandlers.ShowRegister).Name("register")
		route.Post("/register", authhandlers.Register)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", authhandlers.Logout).Name("logout")

		route.Get("/w/{slug}", workspaces.Show).Name("workspaces.show")
		route.Get("/w/{slug}/pages/{pageId}", pages.Show).Name("pages.show")
		route.Get("/w/{slug}/settings", workspaces.Settings).Name("workspaces.settings")

		route.Post("/workspaces", workspaces.Store)
		route.Patch("/workspaces/{workspaceId}", workspaces.Update)
		route.Post("/workspaces/{workspaceId}/members", workspaces.InviteMember)
		route.Patch("/workspaces/{workspaceId}/members/{memberId}", workspaces.UpdateMember)
		route.Delete("/workspaces/{workspaceId}/members/{memberId}", workspaces.RemoveMember)

		route.Get("/settings/account", account.Edit).Name("settings.account")
		route.Patch("/settings/account/profile", account.UpdateProfile)
		route.Patch("/settings/account/password", account.UpdatePassword)

		route.Get("/settings/integrations", integrations.Index).Name("settings.integrations")
		route.Post("/settings/integrations/tokens", integrations.Store)
		route.Delete("/settings/integrations/tokens/{tokenId}", integrations.Destroy)

		route.Prefix("/app-api").Group(func(route *routing.Router) {
			route.Get("/workspaces/{workspaceId}/pages", pages.Index)
			route.Get("/workspaces/{workspaceId}/search", pages.Search)
			route.Post("/workspaces/{workspaceId}/pages", pages.Store)
			route.Patch("/pages/{pageId}", pages.Update)
			route.Delete("/pages/{pageId}", pages.Destroy)
			route.Put("/pages/{pageId}/blocks", blocks.Sync)
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
