package product

import (
	"github.com/go-chi/chi/v5"

	producthandler "folderstructure/internal/handler/product"
)

func RegisterRoutes(r chi.Router, h *producthandler.Handler,) {
	r.Route("/products", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}
