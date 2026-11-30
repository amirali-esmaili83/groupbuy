package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/amirali-esmaili83/groupbuy/services/order/internal/model"
)

var ErrCampaignNotFound = errors.New("campaign not found")

type PriceTier struct {
	MinParticipants int   `json:"min_participants"`
	UnitPrice       int64 `json:"unit_price"`
}

type CampaignDetails struct {
	ID              uuid.UUID            `json:"id"`
	Status          model.CampaignStatus `json:"status"`
	Deadline        time.Time            `json:"deadline"`
	MinParticipants int                  `json:"min_participants"`
	MaxParticipants int                  `json:"max_participants"`
	BasePrice       int64                `json:"base_price"`
	Tiers           []PriceTier          `json:"tiers"`
}

type CampaignClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewCampaignClient(baseURL string) *CampaignClient {
	return &CampaignClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *CampaignClient) GetByID(
	ctx context.Context,
	campaignID uuid.UUID,
) (*CampaignDetails, error) {
	url := c.baseURL + "/campaigns/" + campaignID.String()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create campaign request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request campaign: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, ErrCampaignNotFound
	default:
		return nil, fmt.Errorf(
			"campaign service returned status %d",
			resp.StatusCode,
		)
	}

	var campaign CampaignDetails

	if err := json.NewDecoder(resp.Body).Decode(&campaign); err != nil {
		return nil, fmt.Errorf("decode campaign response: %w", err)
	}

	return &campaign, nil
}
