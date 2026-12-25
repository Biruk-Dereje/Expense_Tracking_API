package product

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"folderstructure/internal/glue/mainroute"
	"folderstructure/internal/handler"
	"folderstructure/platform/logger"
)

func ProductRoute(group chi.Router, h handler.ProductINT, log logger.Logger) {
	routes := []mainroute.Route{
		{
			Method:  http.MethodGet,
			Path:    "/products",
			Handler: h.GetAll,
		},
		{
			Method:  http.MethodGet,
			Path:    "/products/{id}",
			Handler: h.GetByID,
		},
		{
			Method:  http.MethodPost,
			Path:    "/products",
			Handler: h.Create,
		},
		{
			Method:  http.MethodPut,
			Path:    "/products/{id}",
			Handler: h.Update,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/products/{id}",
			Handler: h.Delete,
		},
	}

	mainroute.RegisterRoutes(group, routes, log)
}
