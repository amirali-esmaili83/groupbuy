package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/amirali-esmaili83/groupbuy/services/user/internal/httpx"
	"github.com/amirali-esmaili83/groupbuy/services/user/internal/middleware"
	"github.com/amirali-esmaili83/groupbuy/services/user/internal/model"
	"github.com/amirali-esmaili83/groupbuy/services/user/internal/repository"
	"github.com/amirali-esmaili83/groupbuy/services/user/internal/service"
	"github.com/google/uuid"
)

type UserService interface {
	Register(ctx context.Context, in service.RegisterInput) (model.User, error)
	Login(ctx context.Context, in service.LoginInput) (string, error)
	GetUser(ctx context.Context, id uuid.UUID) (model.User, error)
}

type UserHandler struct {
	svc UserService
}

func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in service.RegisterInput
	err := httpx.DecodeJSON(w, r, &in)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	user, err := h.svc.Register(r.Context(), in)
	if err != nil {
		var ve *service.ValidationError
		switch {
		case errors.As(err, &ve):
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": ve.Message,
				"field": ve.Field,
			})
		case errors.Is(err, repository.ErrEmailTaken):
			httpx.WriteError(w, http.StatusConflict, "email already registered")
		default:
			slog.Error("register failed", "error", err)
			httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in service.LoginInput
	err := httpx.DecodeJSON(w, r, &in)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	token, err := h.svc.Login(r.Context(), in)
	if errors.Is(err, service.ErrInvalidCredentials) {
		httpx.WriteError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		slog.Error("login failed", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"access_token": token,
		"token_type":   "Bearer",
	})
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.svc.GetUser(r.Context(), userID)
	if errors.Is(err, repository.ErrNotFound) {
		httpx.WriteError(w, http.StatusUnauthorized, "account no longer exists, please log in again")
		return
	}
	if err != nil {
		slog.Error("get user failed", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, user)
}
