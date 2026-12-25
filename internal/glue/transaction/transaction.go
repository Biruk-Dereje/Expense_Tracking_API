package transaction

import (
	"folderstructure/internal/glue/mainroute"
	"folderstructure/internal/handler"
	"folderstructure/platform/logger"
	"folderstructure/platform/utils"
	"net/http"

	authmiddleware "folderstructure/internal/handler/middleware"

	"github.com/go-chi/chi/v5"
)

func TransactionRoute(group chi.Router, h handler.TransactionHandler, log logger.Logger, manager *utils.Manager) {
	auth := authmiddleware.RequireAuth(manager)
	routes := []mainroute.Route{
		{
			Method:  http.MethodPost,
			Path:    "/transactions",
			Handler: h.Create,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		}, {
			Method:  http.MethodGet,
			Path:    "/transactions/all",
			Handler: h.GetAll,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		}, {
			Method:  http.MethodGet,
			Path:    "/transactions/{id}",
			Handler: h.GetByID,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
		{
			Method:  http.MethodPut,
			Path:    "/transactions/{id}",
			Handler: h.Update,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/transactions",
			Handler: h.Filter,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/transactions/summary",
			Handler: h.GetSummary,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/transactions/daily-summary",
			Handler: h.GetDailySummary,
			Middleware: []func(http.Handler) http.Handler{
				auth,
			},
		},
	}

	mainroute.RegisterRoutes(group, routes, log)
}
