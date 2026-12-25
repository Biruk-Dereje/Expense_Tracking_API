package user

import (
	"net/http"

	"folderstructure/internal/auth"
	"folderstructure/internal/glue/mainroute"
	"folderstructure/internal/handler"
	authmiddleware "folderstructure/internal/handler/middleware"
	"folderstructure/platform/logger"

	"github.com/go-chi/chi/v5"
)

func UserRoute(group chi.Router, h handler.User, log logger.Logger, manager *auth.Manager) {
	routes := []mainroute.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users/register",
			Handler: h.Register,
		},
		{
			Method:  http.MethodPost,
			Path:    "/users/login",
			Handler: h.Login,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/me",
			Handler: h.Me,
			Middleware: []func(http.Handler) http.Handler{
				authmiddleware.RequireAuth(manager),
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/users/me",
			Handler: h.SoftDelete,
			Middleware: []func(http.Handler) http.Handler{
				authmiddleware.RequireAuth(manager),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/users",
			Handler: h.GetAll,
			Middleware: []func(http.Handler) http.Handler{
				authmiddleware.RequireAuth(manager),
				authmiddleware.RequireRole("admin"),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/healthcheck",
			Handler: h.Health,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/users/me",
			Handler: h.SoftDelete,
			Middleware: []func(http.Handler) http.Handler{
				authmiddleware.RequireAuth(manager),
			},
		},
		{
			Method:  http.MethodPut,
			Path:    "/users/me",
			Handler: h.UpdateProfile,
			Middleware: []func(http.Handler) http.Handler{
				authmiddleware.RequireAuth(manager),
			},
		}, {
			Method:  http.MethodPost,
			Path:    "/users/refresh",
			Handler: h.Refresh,
		}, {
			Method:  http.MethodPost,
			Path:    "/users/logout",
			Handler: h.Logout,
			Middleware: []func(http.Handler) http.Handler{
				authmiddleware.RequireAuth(manager),
			},
		},
	}
	mainroute.RegisterRoutes(group, routes, log)
}
