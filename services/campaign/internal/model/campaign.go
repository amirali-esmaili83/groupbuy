package model

import (
	"time"

	"github.com/google/uuid"
)

type CampaignType string

const (
	TypePurchase CampaignType = "purchase"
	TypeActivity CampaignType = "activity"
)

type CampaignStatus string

const (
	StatusOpen      CampaignStatus = "open"
	StatusActive    CampaignStatus = "active"
	StatusCompleted CampaignStatus = "completed"
	StatusExpired   CampaignStatus = "expired"
	StatusCancelled CampaignStatus = "cancelled"
)

type PriceTier struct {
	MinParticipants int   `json:"min_participants"`
	UnitPrice       int64 `json:"unit_price"`
}

type Campaign struct {
	ID              uuid.UUID      `json:"id"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	Type            CampaignType   `json:"type"`
	CreatorID       uuid.UUID      `json:"creator_id"`
	MinParticipants int            `json:"min_participants"`
	MaxParticipants int            `json:"max_participants"`
	BasePrice       int64          `json:"base_price"`
	Deadline        time.Time      `json:"deadline"`
	Status          CampaignStatus `json:"status"`
	CreatedAt       time.Time      `json:"created_at"`
	Tiers           []PriceTier    `json:"tiers"`
}
