package user

import (
	"net/http"

	"folderstructure/internal/glue/mainroute"
	"folderstructure/internal/handler"
	authmiddleware "folderstructure/internal/handler/middleware"
	userservice "folderstructure/internal/service/user"
	"folderstructure/platform/logger"

	"github.com/go-chi/chi/v5"
)

func UserRoute(group chi.Router, h handler.User, log logger.Logger, issuer *userservice.TokenIssuer) {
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
				authmiddleware.RequireAuth(issuer),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/users",
			Handler: h.GetAll,
			Middleware: []func(http.Handler) http.Handler{
				authmiddleware.RequireAuth(issuer),
				authmiddleware.RequireRole("admin"),
			},
		},
		{
			Method: http.MethodGet,
			Path: "/healthcheck",
			Handler: h.Health,
		},
	}
	mainroute.RegisterRoutes(group, routes, log)
}
