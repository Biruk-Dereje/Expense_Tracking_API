package todo

import (
	"folderstructure/internal/glue/mainroute"
	"folderstructure/internal/handler"
	"folderstructure/platform/logger"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func TodoRoutes(group chi.Router, h handler.TodoHandlerInterface, log logger.Logger) {
	routes := []mainroute.Route{
		{
			Method:     "POST",
			Path:       "api/v1/todo",
			Handler:    h.CreateTodo,
			Middleware: []func(http.Handler) http.Handler{},
		},
		{
			Method:     "PUT",
			Path:       "api/v1/todo/{id}",
			Handler:    h.UpdateTodo,
			Middleware: []func(http.Handler) http.Handler{},
		},
		{
			Method:     "GET",
			Path:       "api/v1/todo",
			Handler:    h.GetAllTodos,
			Middleware: []func(http.Handler) http.Handler{},
		},
		{
			Method:     "GET",
			Path:       "api/v1/todo/{id}",
			Handler:    h.GetTodoByID,
			Middleware: []func(http.Handler) http.Handler{},
		},
		{
			Method:     "DELETE",
			Path:       "api/v1/todo/{id}",
			Handler:    h.SoftDeleteTodo,
			Middleware: []func(http.Handler) http.Handler{},
		},
	}

	mainroute.RegisterRoutes(group, routes, log)
}
