package mainroute

import (
	"net/http"

	// "folderstructure/platform/logger"
	productroute "folderstructure/internal/glue/product"
	producthandler "folderstructure/internal/handler/product"

	"github.com/go-chi/chi/v5"
)

type Route struct {
	Method     string
	Path       string
	Handler    http.HandlerFunc
	Middleware []func(http.Handler) http.Handler
}

func RegisterRoutes(
	r chi.Router,
	productHandler *producthandler.Handler,
) {
	r.Route("/api/v1", func(r chi.Router) {
		productroute.RegisterRoutes(r, productHandler)
	})
}
