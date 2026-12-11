package todo

import (
	"encoding/json"
	"folderstructure/internal/constant/model/db"
	"folderstructure/internal/handler"
	"folderstructure/internal/service"
	"folderstructure/platform/logger"
	"net/http"
)

type TodoService struct {
	TodoService service.TodoInterface
}

func NewTodo(log logger.Logger, service service.TodoInterface) handler.TodoHandlerInterface {
	return &TodoService{
		TodoService: service,
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func (t *TodoService) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req db.CreateTodoParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
		return
	}
	defer r.Body.Close()

	if req.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}

	// Adjust arguments to match handler.TodoInterface
	err := t.TodoService.CreateTodo(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, nil)
}
func (t *TodoService) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "todo id is required"})
		return
	}

	var req db.UpdateTodoParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
		return
	}
	defer r.Body.Close()

	// Adjust arguments to match handler.TodoInterface
	updated, err := t.TodoService.UpdateTodo(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, updated)
}
func (t *TodoService) GetAllTodos(w http.ResponseWriter, r *http.Request) {

}
func (t *TodoService) GetTodoByID(w http.ResponseWriter, r *http.Request) {

}
func (t *TodoService) SoftDeleteTodo(w http.ResponseWriter, r *http.Request) {

}
