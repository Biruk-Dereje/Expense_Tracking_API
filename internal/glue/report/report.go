package report

import (
	"net/http"

	"folderstructure/internal/glue/mainroute"
	"folderstructure/internal/handler"
	authmiddleware "folderstructure/internal/handler/middleware"
	"folderstructure/platform/logger"
	"folderstructure/platform/utils"

	"github.com/go-chi/chi/v5"
)

func ReportRoute(
	group chi.Router,
	h handler.ReportHandler,
	log logger.Logger,
	manager *utils.Manager,
) {
	auth := authmiddleware.RequireAuth(manager)

	routes := []mainroute.Route{
		{
			Method:     http.MethodPost,
			Path:       "/reports/financial",
			Handler:    h.GenerateFinancialReport,
			Middleware: []func(http.Handler) http.Handler{auth},
		},
		{
			Method:     http.MethodGet,
			Path:       "/reports/financial/{id}",
			Handler:    h.GetJob,
			Middleware: []func(http.Handler) http.Handler{auth},
		},
	}

	mainroute.RegisterRoutes(group, routes, log)
}
