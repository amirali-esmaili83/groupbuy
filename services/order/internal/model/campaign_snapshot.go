package model

import (
	"time"

	"github.com/google/uuid"
)

type CampaignStatus string

const (
	CampaignStatusOpen      CampaignStatus = "open"
	CampaignStatusActive    CampaignStatus = "active"
	CampaignStatusCompleted CampaignStatus = "completed"
	CampaignStatusExpired   CampaignStatus = "expired"
	CampaignStatusCancelled CampaignStatus = "cancelled"
)

type CampaignSnapshot struct {
	CampaignID      uuid.UUID      `json:"campaign_id"`
	MinParticipants int            `json:"min_participants"`
	MaxParticipants int            `json:"max_participants"`
	Deadline        time.Time      `json:"deadline"`
	Status          CampaignStatus `json:"status"`
	JoinedCount     int            `json:"joined_count"`
}
