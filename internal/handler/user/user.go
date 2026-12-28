package user

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	userdto "folderstructure/internal/constant/dto/user"
	"folderstructure/internal/constant/entity"
	apperrors "folderstructure/internal/constant/errors"
	authmiddleware "folderstructure/internal/handler/middleware"
	"folderstructure/internal/service"
	userservice "folderstructure/internal/service/user"
	"folderstructure/platform/logger"
	"folderstructure/platform/utils"

	"go.uber.org/zap"
)

type UserHandler struct {
	log     logger.Logger
	service service.User
	auth    *utils.Manager
}
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

var allowedSort = map[string]bool{
	"name":       true,
	"email":      true,
	"created_at": true,
}

func NewUserHandler(log logger.Logger, userService service.User, authManager *utils.Manager) *UserHandler {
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
	refreshToken, err := h.service.CreateRefreshToken(r.Context(), user.ID)
	if err != nil {
		h.log.Error(r.Context(), "Failed to create refresh token", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	writeJSON(w, http.StatusOK, userdto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(expiresAt).Seconds()),
		User:         toUserResponse(user),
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
		if errors.Is(err, apperrors.ErrUserNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "user not found",
			})
			return
		}
		h.log.Error(r.Context(), "Failed to get authenticated User profile", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	req, err := parseListingUserRequest(r.URL.Query())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	users, total, err := h.service.GetAll(r.Context(), entity.UserListOptions{
		Page:   req.Page,
		Limit:  req.Limit,
		Role:   req.Role,
		Search: req.Search,
		Sort:   req.Sort,
		Order:  req.Order,
	})
	if err != nil {
		if errors.Is(err, userservice.ErrInvalidUserList) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		h.log.Error(r.Context(), "Failed to list Users", zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}

	responses := make([]userdto.UserResponse, 0, len(users))
	for i := range users {
		responses = append(responses, toUserResponse(&users[i]))
	}

	totalPages := (total + int64(req.Limit) - 1) / int64(req.Limit)
	writeJSON(w, http.StatusOK, userdto.UserListResponse{
		Data: responses,
		Pagination: userdto.PaginationResponse{
			Page:       req.Page,
			Limit:      req.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

func parseListingUserRequest(query url.Values) (userdto.ListingUserRequest, error) {
	parsePositiveInt32 := func(key string, defaultValue int32) (int32, error) {
		value := query.Get(key)
		if value == "" {
			return defaultValue, nil
		}

		parsed, err := strconv.ParseInt(value, 10, 32)
		if err != nil || parsed < 1 {
			return 0, fmt.Errorf("%s must be a positive number", key)
		}
		return int32(parsed), nil
	}

	page, err := parsePositiveInt32("page", 1)
	if err != nil {
		return userdto.ListingUserRequest{}, err
	}
	limit, err := parsePositiveInt32("limit", 20)
	if err != nil {
		return userdto.ListingUserRequest{}, err
	}
	if limit > 100 {
		return userdto.ListingUserRequest{}, errors.New("limit cannot be greater than 100")
	}
	if (int64(page)-1)*int64(limit) > math.MaxInt32 {
		return userdto.ListingUserRequest{}, errors.New("page is too large")
	}

	role := strings.ToLower(strings.TrimSpace(query.Get("role")))
	if role != "" && role != "user" && role != "admin" {
		return userdto.ListingUserRequest{}, errors.New("role must be user or admin")
	}

	sort := strings.ToLower(strings.TrimSpace(query.Get("sort")))
	if sort == "" {
		sort = "created_at"
	}
	if !allowedSort[sort] {
		return userdto.ListingUserRequest{}, errors.New("sort must be name, email, or created_at")
	}

	order := strings.ToLower(strings.TrimSpace(query.Get("order")))
	if order == "" {
		order = "desc"
	}
	if order != "asc" && order != "desc" {
		return userdto.ListingUserRequest{}, errors.New("order must be asc or desc")
	}

	return userdto.ListingUserRequest{
		Page:   page,
		Limit:  limit,
		Role:   role,
		Search: strings.TrimSpace(query.Get("search")),
		Sort:   sort,
		Order:  order,
	}, nil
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
		case errors.Is(err, apperrors.ErrUserNotFound):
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
		case errors.Is(err, apperrors.ErrUserNotFound):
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
		return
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

func (h *UserHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req userdto.RefreshRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request payload",
		})
		return
	}

	defer r.Body.Close()

	if req.RefreshToken == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "refresh token is required",
		})
		return
	}

	tokens, err := h.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, userservice.ErrInvalidRefreshToken) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Invalid or Expired refresh token",
			})
			return
		}
		h.log.Error(r.Context(), "Failed to refresh authentication",
			zap.Error(err))
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, userdto.AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    tokens.TokenType,
		ExpiresIn:    tokens.ExpiresIn,
	})
}

func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	principal, ok := authmiddleware.AuthenticatedUserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
		return
	}

	var req userdto.LogoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request payload",
		})
		return
	}

	defer r.Body.Close()

	if req.RefreshToken == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "refresh token is required",
		})
		return
	}

	if err := h.service.Logout(r.Context(), principal.ID, req.RefreshToken); err != nil {
		if errors.Is(err, userservice.ErrInvalidRefreshToken) {
			http.Error(
				w,
				"invalid or expired refresh token",
				http.StatusUnauthorized,
			)
			return
		}

		// Keep your existing unexpected-error logging here.
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "logged out successfully",
	})
}
