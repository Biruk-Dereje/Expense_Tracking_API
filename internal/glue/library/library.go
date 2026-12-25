package library

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"folderstructure/internal/glue/mainroute"
	"folderstructure/internal/handler"
	"folderstructure/platform/logger"
)

func LibraryRoute(group chi.Router, h handler.LibraryINT, log logger.Logger) {
	routes := []mainroute.Route{
		{
			Method:  http.MethodGet,
			Path:    "/libraries",
			Handler: h.GetAll,
		},
		{
			Method:  http.MethodGet,
			Path:    "/libraries/{id}",
			Handler: h.GetByID,
		},
		{
			Method:  http.MethodPost,
			Path:    "/libraries",
			Handler: h.Create,
		},
		{
			Method:  http.MethodPut,
			Path:    "/libraries/{id}",
			Handler: h.Update,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/libraries/{id}",
			Handler: h.Delete,
		},
	}

	mainroute.RegisterRoutes(group, routes, log)
}
