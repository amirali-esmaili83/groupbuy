package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/amirali-esmaili83/groupbuy/services/order/internal/client"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/model"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/repository"
)

type CampaignReader interface {
	GetByID(
		ctx context.Context,
		campaignID uuid.UUID,
	) (*client.CampaignDetails, error)
}

type ParticipationRepository interface {
	Join(
		ctx context.Context,
		in repository.JoinInput,
	) (model.Participation, error)
}

type ParticipationService struct {
	campaigns CampaignReader
	repo      ParticipationRepository
}

func NewParticipationService(
	campaigns CampaignReader,
	repo ParticipationRepository,
) *ParticipationService {
	return &ParticipationService{
		campaigns: campaigns,
		repo:      repo,
	}
}

func (s *ParticipationService) Join(
	ctx context.Context,
	campaignID, userID uuid.UUID,
) (model.Participation, error) {
	campaign, err := s.campaigns.GetByID(ctx, campaignID)
	if err != nil {
		return model.Participation{},
			fmt.Errorf("get campaign: %w", err)
	}

	in := repository.JoinInput{
		Campaign: model.CampaignSnapshot{
			CampaignID:      campaign.ID,
			MinParticipants: campaign.MinParticipants,
			MaxParticipants: campaign.MaxParticipants,
			Deadline:        campaign.Deadline,
			Status:          campaign.Status,
		},
		UserID:     userID,
		BasePrice:  campaign.BasePrice,
		PriceTiers: campaign.Tiers,
	}

	participation, err := s.repo.Join(ctx, in)
	if err != nil {
		return model.Participation{},
			fmt.Errorf("join campaign: %w", err)
	}

	return participation, nil
}
