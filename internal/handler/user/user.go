package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"folderstructure/internal/auth"
	"folderstructure/internal/constant/entity"
	userdto "folderstructure/internal/dto/user"
	authmiddleware "folderstructure/internal/handler/middleware"
	"folderstructure/internal/service"
	userservice "folderstructure/internal/service/user"
	"folderstructure/internal/storage"
	"folderstructure/platform/logger"

	"go.uber.org/zap"
)

type UserHandler struct {
	log     logger.Logger
	service service.User
	auth    *auth.Manager
}

func NewUserHandler(log logger.Logger, userService service.User, authManager *auth.Manager) *UserHandler {
	return &UserHandler{log: log, service: userService, auth: authManager}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req userdto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
		return
	}
	// r.Context().Value("role")
	user, err := h.service.Register(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		status := http.StatusInternalServerError
		message := "internal server error"
		switch {
		case errors.Is(err, userservice.ErrInvalidUser):
			status, message = http.StatusBadRequest, err.Error()
		case errors.Is(err, userservice.ErrEmailAlreadyUsed):
			status, message = http.StatusConflict, err.Error()
		}
		writeJSON(w, status, map[string]string{"error": message})
		return
	}

	writeJSON(w, http.StatusCreated, toUserResponse(user))
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req userdto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
		return
	}

	user, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, userservice.ErrInvalidCredentials) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid email or password"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	accessToken, expiresAt, err := h.auth.IssueAccessToken(user.ID, user.Role)
	if err != nil {
		h.log.Error(r.Context(), "Failed to issue User access token", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	writeJSON(w, http.StatusOK, userdto.AuthResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(time.Until(expiresAt).Seconds()),
		User:        toUserResponse(user),
	})
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	user, err := h.service.GetByID(r.Context(), principal.ID)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		h.log.Error(r.Context(), "Failed to get authenticated User profile", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.GetAll(r.Context())
	if err != nil {
		h.log.Error(r.Context(), "Failed to list Users", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	responses := make([]userdto.UserResponse, 0, len(users))
	for i := range users {
		responses = append(responses, toUserResponse(&users[i]))
	}
	writeJSON(w, http.StatusOK, responses)
}

func (h *UserHandler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, " Method not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("content type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())

	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	var req userdto.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request payload",
		})
		return
	}
	defer r.Body.Close()

	user, err := h.service.UpdateProfile(
		r.Context(),
		principal.ID,
		req.Name,
		req.Email,
	)

	if err != nil {
		switch {
		case errors.Is(err, userservice.ErrInvalidUser):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
		case errors.Is(err, userservice.ErrEmailAlreadyUsed):
			writeJSON(w, http.StatusConflict, map[string]string{
				"error": err.Error(),
			})
		case errors.Is(err, storage.ErrUserNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "User not found",
			})
		default:
			h.log.Error(r.Context(), "faild to update user profile",
				zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (h *UserHandler) SoftDelete(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	err := h.service.SoftDelete(r.Context(), principal.ID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrUserNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "user not found",
			})
		default:
			h.log.Error(r.Context(), "Failed to delete the user",
				zap.Error(err))
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Internal Server Error",
			})
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"error": "user deleted successfully",
	})
}

func toUserResponse(user *entity.User) userdto.UserResponse {
	return userdto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
