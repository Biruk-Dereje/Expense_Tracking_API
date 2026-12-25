package category

import (
	"folderstructure/internal/glue/mainroute"
	"folderstructure/internal/handler"
	"folderstructure/platform/logger"
	"folderstructure/platform/utils"
	"net/http"

	authmiddleware "folderstructure/internal/handler/middleware"

	"github.com/go-chi/chi/v5"
)

func CategoryRoute(group chi.Router, h handler.CategoryHandler, log logger.Logger, manager *utils.Manager) {
	auth := authmiddleware.RequireAuth(manager)
	routes := []mainroute.Route{
		{
			Method:  http.MethodPost,
			Path:    "/categories",
			Handler: h.Create,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		}, {
			Method:  http.MethodGet,
			Path:    "/categories",
			Handler: h.GetAll,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/categories/{id}",
			Handler: h.GetByID,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
		{
			Method:  http.MethodPut,
			Path:    "/categories/{id}",
			Handler: h.Update,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/categories/{id}",
			Handler: h.SoftDelete,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
	}

	mainroute.RegisterRoutes(group, routes, log)
}
