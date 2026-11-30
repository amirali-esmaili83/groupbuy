package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/amirali-esmaili83/groupbuy/services/order/internal/client"
	"github.com/amirali-esmaili83/groupbuy/services/order/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCampaignNotJoinable = errors.New("campaign is not joinable")
	ErrDeadlinePassed      = errors.New("campaign deadline has passed")
	ErrCampaignFull        = errors.New("campaign is full")
	ErrAlreadyJoined       = errors.New("user already joined campaign")
)

type ParticipationRepository struct {
	pool *pgxpool.Pool
}

type JoinInput struct {
	Campaign   model.CampaignSnapshot
	UserID     uuid.UUID
	BasePrice  int64
	PriceTiers []client.PriceTier
}

func NewParticipationRepository(pool *pgxpool.Pool) *ParticipationRepository {
	return &ParticipationRepository{
		pool: pool,
	}
}

func ensureAndLockSnapshot(
	ctx context.Context,
	tx pgx.Tx,
	initial model.CampaignSnapshot,
) (model.CampaignSnapshot, error) {
	insertQuery := `
        INSERT INTO campaign_snapshots (
            campaign_id,
            min_participants,
            max_participants,
            deadline,
            status
        )
        VALUES ($1, $2, $3, $4, $5)
        ON CONFLICT (campaign_id) DO NOTHING
    `

	_, err := tx.Exec(
		ctx,
		insertQuery,
		initial.CampaignID,
		initial.MinParticipants,
		initial.MaxParticipants,
		initial.Deadline,
		initial.Status,
	)
	if err != nil {
		return model.CampaignSnapshot{},
			fmt.Errorf("ensure campaign snapshot: %w", err)
	}

	selectQuery := `
        SELECT
            campaign_id,
            min_participants,
            max_participants,
            deadline,
            status,
            joined_count
        FROM campaign_snapshots
        WHERE campaign_id = $1
        FOR UPDATE
    `

	var snapshot model.CampaignSnapshot

	err = tx.QueryRow(
		ctx,
		selectQuery,
		initial.CampaignID,
	).Scan(
		&snapshot.CampaignID,
		&snapshot.MinParticipants,
		&snapshot.MaxParticipants,
		&snapshot.Deadline,
		&snapshot.Status,
		&snapshot.JoinedCount,
	)
	if err != nil {
		return model.CampaignSnapshot{},
			fmt.Errorf("lock campaign snapshot: %w", err)
	}

	return snapshot, nil
}

func checkJoinAllowed(
	current model.CampaignSnapshot,
	locked model.CampaignSnapshot,
	now time.Time,
) error {
	if current.Status != model.CampaignStatusOpen &&
		current.Status != model.CampaignStatusActive {
		return ErrCampaignNotJoinable
	}

	if !now.Before(current.Deadline) {
		return ErrDeadlinePassed
	}

	if locked.JoinedCount >= current.MaxParticipants {
		return ErrCampaignFull
	}

	return nil
}

func calculateUnitPrice(
	basePrice int64,
	tiers []client.PriceTier,
	participants int,
) int64 {
	price := basePrice

	for _, tier := range tiers {
		if participants < tier.MinParticipants {
			break
		}

		price = tier.UnitPrice
	}

	return price
}

func (r *ParticipationRepository) Join(
	ctx context.Context,
	in JoinInput,
) (model.Participation, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Participation{},
			fmt.Errorf("begin join transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	locked, err := ensureAndLockSnapshot(
		ctx,
		tx,
		in.Campaign,
	)
	if err != nil {
		return model.Participation{}, err
	}

	if err := checkJoinAllowed(
		in.Campaign,
		locked,
		time.Now(),
	); err != nil {
		return model.Participation{}, err
	}

	participants := locked.JoinedCount + 1

	price := calculateUnitPrice(
		in.BasePrice,
		in.PriceTiers,
		participants,
	)

	participation := model.Participation{
		ID:          uuid.New(),
		CampaignID:  in.Campaign.CampaignID,
		UserID:      in.UserID,
		PriceAtJoin: price,
	}

	insertQuery := `
        INSERT INTO participations (
			id,
            campaign_id,
            user_id,
            price_at_join
        )
        VALUES ($1, $2, $3, $4)
		ON CONFLICT (campaign_id, user_id) DO NOTHING
		RETURNING status, created_at
    `

	err = tx.QueryRow(
		ctx,
		insertQuery,
		participation.ID,
		participation.CampaignID,
		participation.UserID,
		participation.PriceAtJoin,
	).Scan(
		&participation.Status,
		&participation.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Participation{}, ErrAlreadyJoined
	}

	if err != nil {
		return model.Participation{},
			fmt.Errorf("insert participation: %w", err)
	}

	updateQuery := `
        UPDATE campaign_snapshots
        SET joined_count = joined_count + 1
        WHERE campaign_id = $1
    `

	tag, err := tx.Exec(
		ctx,
		updateQuery,
		participation.CampaignID,
	)
	if err != nil {
		return model.Participation{},
			fmt.Errorf("increment joined count: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return model.Participation{},
			errors.New("expected exactly one snapshot update")
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Participation{},
			fmt.Errorf("commit join transaction: %w", err)
	}

	return participation, nil
}
