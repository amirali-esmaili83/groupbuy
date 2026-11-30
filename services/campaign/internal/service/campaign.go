package service

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/model"
	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/repository"
	"github.com/google/uuid"
)

type CampaignRepository interface {
	Create(ctx context.Context, c *model.Campaign) error
	GetByID(ctx context.Context, id uuid.UUID) (model.Campaign, error)
	List(ctx context.Context, f repository.ListFilter) ([]model.Campaign, error)
	Cancel(ctx context.Context, campaignID, actorID uuid.UUID) error
}

type ValidationError struct {
	Field   string
	Message string
}

type ListInput struct {
	Status model.CampaignStatus
	Type   model.CampaignType
	Limit  *int
	Offset int
}

type ListResult struct {
	Items  []model.Campaign
	Limit  int
	Offset int
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

type CampaignService struct {
	repo CampaignRepository
}

func NewCampaignService(repo CampaignRepository) *CampaignService {
	return &CampaignService{
		repo: repo,
	}
}

type CreateCampaignInput struct {
	Title           string             `json:"title"`
	Description     string             `json:"description"`
	Type            model.CampaignType `json:"type"`
	MinParticipants int                `json:"min_participants"`
	MaxParticipants int                `json:"max_participants"`
	BasePrice       int64              `json:"base_price"`
	Deadline        time.Time          `json:"deadline"`
	Tiers           []model.PriceTier  `json:"tiers"`
}

func (s *CampaignService) Create(ctx context.Context, creatorID uuid.UUID, in CreateCampaignInput) (model.Campaign, error) {
	title := strings.TrimSpace(in.Title)
	description := strings.TrimSpace(in.Description)

	titleLen := utf8.RuneCountInString(title)
	if titleLen < 1 || titleLen > 200 {
		return model.Campaign{}, &ValidationError{Field: "title", Message: "must be between 1 and 200 characters"}
	}
	if utf8.RuneCountInString(description) > 2000 {
		return model.Campaign{}, &ValidationError{Field: "description", Message: "must be at most 2000 characters"}
	}
	if in.Type != model.TypePurchase && in.Type != model.TypeActivity {
		return model.Campaign{}, &ValidationError{Field: "type", Message: "must be purchase or activity"}
	}
	if in.MinParticipants < 1 {
		return model.Campaign{}, &ValidationError{Field: "min_participants", Message: "must be at least 1"}
	}
	if in.MaxParticipants < in.MinParticipants || in.MaxParticipants > 10000 {
		return model.Campaign{}, &ValidationError{Field: "max_participants", Message: "must be between min_participants and 10000"}
	}
	if in.BasePrice < 0 {
		return model.Campaign{}, &ValidationError{Field: "base_price", Message: "must not be negative"}
	}

	now := time.Now()
	if !in.Deadline.After(now) || in.Deadline.After(now.AddDate(1, 0, 0)) {
		return model.Campaign{}, &ValidationError{Field: "deadline", Message: "must be in the future and within one year"}
	}
	if len(in.Tiers) > 10 {
		return model.Campaign{}, &ValidationError{Field: "tiers", Message: "at most 10 tiers allowed"}
	}

	slices.SortFunc(in.Tiers, func(a, b model.PriceTier) int {
		return cmp.Compare(a.MinParticipants, b.MinParticipants)
	})

	err := validateTiers(in.Tiers, in.MaxParticipants, in.BasePrice)
	if err != nil {
		return model.Campaign{}, err
	}

	if in.Tiers == nil {
		in.Tiers = []model.PriceTier{}
	}

	c := model.Campaign{
		Title:           title,
		Description:     description,
		Type:            in.Type,
		CreatorID:       creatorID,
		MinParticipants: in.MinParticipants,
		MaxParticipants: in.MaxParticipants,
		BasePrice:       in.BasePrice,
		Deadline:        in.Deadline,
		Tiers:           in.Tiers,
	}
	err = s.repo.Create(ctx, &c)
	if err != nil {
		return model.Campaign{}, fmt.Errorf("create campaign: %w", err)
	}
	return c, nil
}

// validateTiers checks the tier rules. It expects tiers to be
// sorted by MinParticipants
func validateTiers(tiers []model.PriceTier, maxParticipants int, basePrice int64) error {
	for _, t := range tiers {
		if t.MinParticipants < 2 || t.MinParticipants > maxParticipants {
			return &ValidationError{Field: "tiers", Message: "min_participants must be between 2 and max_participants"}
		}
		if t.UnitPrice < 0 || t.UnitPrice >= basePrice {
			return &ValidationError{Field: "tiers", Message: "unit_price must be at least 0 and less than base_price"}
		}
	}

	for i := 1; i < len(tiers); i++ {
		if tiers[i].MinParticipants == tiers[i-1].MinParticipants {
			return &ValidationError{Field: "tiers", Message: "duplicate min_participants"}
		}
		if tiers[i].UnitPrice >= tiers[i-1].UnitPrice {
			return &ValidationError{Field: "tiers", Message: "unit_price must decrease as min_participants increases"}
		}
	}
	return nil
}

func (s *CampaignService) Get(ctx context.Context, id uuid.UUID) (model.Campaign, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.Campaign{}, fmt.Errorf("get campaign: %w", err)
	}
	return c, nil
}

func (s *CampaignService) List(ctx context.Context, in ListInput) (ListResult, error) {
	switch in.Type {
	case "", model.TypePurchase, model.TypeActivity:
		// Valid type
	default:
		return ListResult{}, &ValidationError{
			Field:   "type",
			Message: "invalid campaign type",
		}
	}
	switch in.Status {
	case "",
		model.StatusOpen,
		model.StatusActive,
		model.StatusCompleted,
		model.StatusExpired,
		model.StatusCancelled:
		// Valid status
	default:
		return ListResult{}, &ValidationError{
			Field:   "status",
			Message: "invalid campaign status",
		}
	}

	limit := 20

	if in.Limit != nil {
		limit = *in.Limit
	}

	if limit < 1 || limit > 100 {
		return ListResult{}, &ValidationError{
			Field:   "limit",
			Message: "limit must be between 1 and 100",
		}
	}

	if in.Offset < 0 || in.Offset > 10000 {
		return ListResult{}, &ValidationError{
			Field:   "offset",
			Message: "offset must be between 0 and 10000",
		}
	}

	filter := repository.ListFilter{
		Status: in.Status,
		Type:   in.Type,
		Limit:  limit,
		Offset: in.Offset,
	}

	campaigns, err := s.repo.List(ctx, filter)

	if err != nil {
		return ListResult{}, fmt.Errorf(
			"list campaigns: %w", err,
		)
	}

	return ListResult{
		Items:  campaigns,
		Limit:  limit,
		Offset: in.Offset,
	}, nil
}

func (s *CampaignService) Cancel(
	ctx context.Context,
	campaignID, actorID uuid.UUID,
) error {
	err := s.repo.Cancel(ctx, campaignID, actorID)

	if err != nil {
		return fmt.Errorf("cancel campaign: %w", err)
	}

	return nil
}
