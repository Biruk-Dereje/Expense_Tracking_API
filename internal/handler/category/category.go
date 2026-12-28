package category

import (
	"folderstructure/internal/handler"
	authmiddleware "folderstructure/internal/handler/middleware"
	"folderstructure/internal/service"
	"folderstructure/platform/logger"
	"net/http"

	categoryrequest "folderstructure/internal/constant/dto/category/request"
	categoryresponse "folderstructure/internal/constant/dto/category/response"
	"folderstructure/internal/constant/entity"

	// authmiddleware "folderstructure/internal/handler/middleware"
	categoryservice "folderstructure/internal/service/category"

	"encoding/json"
	"errors"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type CategoryHandler struct {
	log     logger.Logger
	service service.Category
}

var _ handler.CategoryHandler = (*CategoryHandler)(nil)

func NewCategoryHandler(log logger.Logger, categoryService service.Category,
) *CategoryHandler {
	return &CategoryHandler{
		log:     log,
		service: categoryService,
	}
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	defer r.Body.Close()

	var req categoryrequest.CreateCategoryRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request payload",
		})
		return
	}

	created, err := h.service.Create(
		r.Context(),
		principal.ID,
		req.Name,
		req.Description,
	)

	if err != nil {
		switch {
		case errors.Is(err, categoryservice.ErrInvalidCategory):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, categoryservice.ErrCategoryAlreadyExists):
			writeJSON(w, http.StatusConflict, map[string]string{
				"error": err.Error(),
			})

		default:
			h.log.Error(r.Context(), "Failed to Create Category", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}
	writeJSON(w, http.StatusCreated, toCategoryResponse(created))
}

func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	categories, err := h.service.GetAll(r.Context(), principal.ID)
	if err != nil {
		h.log.Error(r.Context(), "Failed to Create category", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
		return
	}

	responses := make([]categoryresponse.CategoryResponse, 0, len(categories))

	for i := range categories {
		responses = append(responses, toCategoryResponse(&categories[i]))
	}

	writeJSON(w, http.StatusOK, categoryresponse.CategoryListResponse{
		Data: responses,
	})
}

// GetByID retrieves one category belonging to the authenticated user.
func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	categoryID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid category ID",
		})
		return
	}

	category, err := h.service.GetByID(
		r.Context(),
		principal.ID,
		categoryID,
	)
	if err != nil {
		switch {
		case errors.Is(err, categoryservice.ErrInvalidCategory):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, categoryservice.ErrCategoryNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "category not found",
			})

		default:
			h.log.Error(r.Context(), "Failed to retrieve category", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, toCategoryResponse(category))
}

// Update updates an existing category.
func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	categoryID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid category ID",
		})
		return
	}

	defer r.Body.Close()

	var req categoryrequest.UpdateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request payload",
		})
		return
	}

	updated, err := h.service.Update(
		r.Context(),
		principal.ID,
		categoryID,
		req.Name,
		req.Description,
	)
	if err != nil {
		switch {
		case errors.Is(err, categoryservice.ErrInvalidCategory):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, categoryservice.ErrCategoryAlreadyExists):
			writeJSON(w, http.StatusConflict, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, categoryservice.ErrCategoryNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "category not found",
			})

		default:
			h.log.Error(r.Context(), "Failed to update category", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, toCategoryResponse(updated))
}

// SoftDelete marks a category as deleted.
func (h *CategoryHandler) SoftDelete(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	categoryID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid category ID",
		})
		return
	}

	err = h.service.SoftDelete(
		r.Context(),
		principal.ID,
		categoryID,
	)
	if err != nil {
		switch {
		case errors.Is(err, categoryservice.ErrInvalidCategory):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, categoryservice.ErrCategoryNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "category not found",
			})

		default:
			h.log.Error(r.Context(), "Failed to delete category", zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "category deleted successfully",
	})
}

// toCategoryResponse converts an application entity to an HTTP response.
func toCategoryResponse(category *entity.Category) categoryresponse.CategoryResponse {
	return categoryresponse.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
