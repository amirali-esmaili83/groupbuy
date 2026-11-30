package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/httpx"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/middleware"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/model"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/repository"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type CampaignService interface {
	Create(ctx context.Context, creatorID uuid.UUID, in service.CreateCampaignInput) (model.Campaign, error)
	Get(ctx context.Context, id uuid.UUID) (model.Campaign, error)
	List(ctx context.Context, in service.ListInput) (service.ListResult, error)
	Cancel(ctx context.Context, campaignID, actorID uuid.UUID) error
}

type CampaignHandler struct {
	svc CampaignService
}

type listResponse struct {
	Items  []model.Campaign `json:"items"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}

func NewCampaignHandler(svc CampaignService) *CampaignHandler {
	return &CampaignHandler{svc: svc}
}

func (h *CampaignHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var in service.CreateCampaignInput
	err := httpx.DecodeJSON(w, r, &in)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	campaign, err := h.svc.Create(r.Context(), userID, in)
	if err != nil {
		var ve *service.ValidationError
		if errors.As(err, &ve) {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": ve.Message,
				"field": ve.Field,
			})
			return
		}
		slog.Error("create campaign failed", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, campaign)
}

func (h *CampaignHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid campaign id")
		return
	}

	campaign, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "campaign not found")
		return
	}
	if err != nil {
		slog.Error("get campaign failed", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, campaign)
}

func (h *CampaignHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	in := service.ListInput{
		Type:   model.CampaignType(query.Get("type")),
		Status: model.CampaignStatus(query.Get("status")),
	}

	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))

		if err != nil {
			httpx.WriteError(
				w,
				http.StatusBadRequest,
				"limit must be an integer",
			)
			return
		}

		in.Limit = &limit
	}

	if query.Has("offset") {
		offset, err := strconv.Atoi(query.Get("offset"))

		if err != nil {
			httpx.WriteError(
				w,
				http.StatusBadRequest,
				"offset must be an integer",
			)
			return
		}

		in.Offset = offset
	}

	result, err := h.svc.List(r.Context(), in)

	if err != nil {
		var validationErr *service.ValidationError

		if errors.As(err, &validationErr) {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"field": validationErr.Field,
				"error": validationErr.Message,
			})
			return
		}

		slog.Error("failed to list campaigns", "error", err)

		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"internal error",
		)
		return
	}

	response := listResponse{
		Items:  result.Items,
		Limit:  result.Limit,
		Offset: result.Offset,
	}

	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *CampaignHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpx.WriteError(
			w,
			http.StatusUnauthorized,
			"unauthorized",
		)
		return
	}

	campaignID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"invalid campaign id",
		)
		return
	}

	err = h.svc.Cancel(r.Context(), campaignID, actorID)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			httpx.WriteError(
				w,
				http.StatusNotFound,
				"campaign not found",
			)

		case errors.Is(err, repository.ErrCampaignForbidden):
			httpx.WriteError(
				w,
				http.StatusForbidden,
				"forbidden",
			)

		case errors.Is(err, repository.ErrCampaignNotOpen):
			httpx.WriteError(
				w,
				http.StatusConflict,
				"campaign is not open",
			)

		default:
			slog.Error(
				"failed to cancel campaign",
				"error", err,
			)

			httpx.WriteError(
				w,
				http.StatusInternalServerError,
				"internal error",
			)
		}

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
