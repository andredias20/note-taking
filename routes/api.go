package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/mcp"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/mcp", mcp.Handle)
	route.Get("/mcp", mcp.MethodNotAllowed)
	route.Options("/mcp", mcp.Preflight)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"name":    "Notecraft",
		"laravel": laravel.Version,
	})
}
