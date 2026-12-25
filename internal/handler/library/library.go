package library

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"folderstructure/internal/constant/entity"
	libraryrequest "folderstructure/internal/constant/dto/library/request"
	libraryresponse "folderstructure/internal/constant/dto/library/response"
	handlerContract "folderstructure/internal/handler"
	"folderstructure/internal/service"
	"folderstructure/platform/logger"
)

type Library struct {
	log     logger.Logger
	service service.Library
}

func NewLibrary(log logger.Logger, libraryService service.Library) handlerContract.LibraryINT {
	return &Library{
		log:     log,
		service: libraryService,
	}
}

func (h *Library) Create(w http.ResponseWriter, r *http.Request) {
	var req libraryrequest.CreateLibraryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(r.Context(), w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
		return
	}
	defer r.Body.Close()

	library := &entity.Library{
		Name:     req.Name,
		Category: req.Category,
	}
	if err := h.service.Create(r.Context(), library); err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	h.writeJSON(r.Context(), w, http.StatusCreated, map[string]string{"message": "Library created successfully"})
}

func (h *Library) GetAll(w http.ResponseWriter, r *http.Request) {
	libraries, err := h.service.GetAll(r.Context())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	responses := make([]libraryresponse.LibraryResponse, 0, len(libraries))
	for _, library := range libraries {
		responses = append(responses, toResponse(library))
	}
	h.writeJSON(r.Context(), w, http.StatusOK, responses)
}

func (h *Library) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !validLibraryID(id) {
		h.writeJSON(r.Context(), w, http.StatusBadRequest, map[string]string{"error": "invalid library ID"})
		return
	}

	library, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	h.writeJSON(r.Context(), w, http.StatusOK, toResponse(*library))
}

func (h *Library) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !validLibraryID(id) {
		h.writeJSON(r.Context(), w, http.StatusBadRequest, map[string]string{"error": "invalid library ID"})
		return
	}

	var req libraryrequest.UpdateLibraryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeJSON(r.Context(), w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
		return
	}
	defer r.Body.Close()

	library, err := h.service.Update(r.Context(), &entity.Library{
		ID:       id,
		Name:     req.Name,
		Category: req.Category,
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	h.writeJSON(r.Context(), w, http.StatusOK, toResponse(*library))
}

func (h *Library) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !validLibraryID(id) {
		h.writeJSON(r.Context(), w, http.StatusBadRequest, map[string]string{"error": "invalid library ID"})
		return
	}

	if err := h.service.SoftDelete(r.Context(), id); err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	h.writeJSON(r.Context(), w, http.StatusOK, map[string]string{"message": "Library deleted successfully"})
}

func (h *Library) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidLibrary):
		h.writeJSON(r.Context(), w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, service.ErrLibraryNotFound):
		h.writeJSON(r.Context(), w, http.StatusNotFound, map[string]string{"error": "library not found"})
	default:
		h.log.Error(r.Context(), "Library request failed", zap.Error(err))
		h.writeJSON(r.Context(), w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}
}

func validLibraryID(id string) bool {
	value, err := strconv.ParseInt(id, 10, 32)
	return err == nil && value > 0
}

func toResponse(library entity.Library) libraryresponse.LibraryResponse {
	return libraryresponse.LibraryResponse{
		ID:        library.ID,
		Name:      library.Name,
		Category:  library.Category,
		IsDeleted: library.Is_Deleted,
	}
}

func (h *Library) writeJSON(ctx context.Context, w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.log.Error(ctx, "Failed to encode Library response", zap.Error(err))
	}
}
