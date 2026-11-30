package model

import (
	"time"

	"github.com/google/uuid"
)

type ParticipationStatus string

const (
	ParticipationStatusJoined    ParticipationStatus = "joined"
	ParticipationStatusConfirmed ParticipationStatus = "confirmed"
	ParticipationStatusCancelled ParticipationStatus = "cancelled"
	ParticipationStatusRefunded  ParticipationStatus = "refunded"
)

type Participation struct {
	ID          uuid.UUID           `json:"id"`
	CampaignID  uuid.UUID           `json:"campaign_id"`
	UserID      uuid.UUID           `json:"user_id"`
	Status      ParticipationStatus `json:"status"`
	PriceAtJoin int64               `json:"price_at_join"`
	CreatedAt   time.Time           `json:"created_at"`
}
