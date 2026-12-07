package bootstrap

import (
	"log/slog"

	"go.laravel.com/web"
)

type SecurityHeaders struct{}

func (SecurityHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	resp := next(r).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("X-Frame-Options", "DENY").
		WithHeader("Referrer-Policy", "strict-origin-when-cross-origin")

	if resp.Status >= 400 {
		slog.WarnContext(r, "http error response",
			"method", r.Method,
			"path", r.URL.Path,
			"status", resp.Status,
		)
	}

	return resp
}
