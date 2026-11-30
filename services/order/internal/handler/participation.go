package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/amirali-esmaili83/groupbuy/services/order/internal/client"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/httpx"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/middleware"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/model"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/repository"
)

type ParticipationService interface {
	Join(
		ctx context.Context,
		campaignID, userID uuid.UUID,
	) (model.Participation, error)
}

type ParticipationHandler struct {
	service ParticipationService
}

func NewParticipationHandler(
	service ParticipationService,
) *ParticipationHandler {
	return &ParticipationHandler{
		service: service,
	}
}

func (h *ParticipationHandler) Join(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := middleware.UserIDFromContext(r.Context())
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

	participation, err := h.service.Join(
		r.Context(),
		campaignID,
		userID,
	)

	if err != nil {
		switch {
		case errors.Is(err, client.ErrCampaignNotFound):
			httpx.WriteError(
				w, http.StatusNotFound,
				"campaign not found",
			)

		case errors.Is(err, repository.ErrAlreadyJoined):
			httpx.WriteError(
				w, http.StatusConflict,
				"user already joined campaign",
			)

		case errors.Is(err, repository.ErrCampaignFull):
			httpx.WriteError(
				w, http.StatusConflict,
				"campaign is full",
			)

		case errors.Is(err, repository.ErrDeadlinePassed):
			httpx.WriteError(
				w, http.StatusConflict,
				"campaign deadline has passed",
			)

		case errors.Is(err, repository.ErrCampaignNotJoinable):
			httpx.WriteError(
				w, http.StatusConflict,
				"campaign is not joinable",
			)

		default:
			slog.Error(
				"failed to join campaign",
				"error", err,
			)

			httpx.WriteError(
				w, http.StatusInternalServerError,
				"internal error",
			)
		}

		return
	}

	httpx.WriteJSON(
		w,
		http.StatusCreated,
		participation,
	)
}
