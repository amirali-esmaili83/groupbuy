package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/amirali-esmaili83/groupbuy/services/campaign/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound          = errors.New("campaign not found")
	ErrCampaignForbidden = errors.New("campaign belongs to another user")
	ErrCampaignNotOpen   = errors.New("campaign is not open")
)

type CampaignRepository struct {
	pool *pgxpool.Pool
}

type ListFilter struct {
	Status model.CampaignStatus
	Type   model.CampaignType
	Limit  int
	Offset int
}

func NewCampaignRepository(pool *pgxpool.Pool) *CampaignRepository {
	return &CampaignRepository{pool: pool}
}

func (r *CampaignRepository) Create(ctx context.Context, c *model.Campaign) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO campaigns (id, title, description, type, creator_id,
		     min_participants, max_participants, base_price, deadline)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING status, created_at`,
		c.ID, c.Title, c.Description, c.Type,
		c.CreatorID, c.MinParticipants, c.MaxParticipants,
		c.BasePrice, c.Deadline,
	).Scan(&c.Status, &c.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert campaigns: %w", err)
	}

	for _, tier := range c.Tiers {
		_, err = tx.Exec(ctx,
			`INSERT INTO price_tiers (id, campaign_id, min_participants, unit_price)
			 VALUES ($1, $2, $3, $4)`,
			uuid.New(), c.ID, tier.MinParticipants, tier.UnitPrice,
		)
		if err != nil {
			return fmt.Errorf("insert price tier: %w", err)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (r *CampaignRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Campaign, error) {
	var c model.Campaign
	err := r.pool.QueryRow(ctx,
		`SELECT id, title, description, type, creator_id,
		     min_participants, max_participants, base_price,
		     deadline, status, created_at
		 FROM campaigns WHERE id = $1`,
		id,
	).Scan(&c.ID, &c.Title, &c.Description, &c.Type, &c.CreatorID,
		&c.MinParticipants, &c.MaxParticipants, &c.BasePrice,
		&c.Deadline, &c.Status, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Campaign{}, ErrNotFound
	}
	if err != nil {
		return model.Campaign{}, fmt.Errorf("get campaign: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT min_participants, unit_price
		 FROM price_tiers WHERE campaign_id = $1
		 ORDER BY min_participants`,
		id,
	)
	if err != nil {
		return model.Campaign{}, fmt.Errorf("query price tiers: %w", err)
	}
	defer rows.Close()

	c.Tiers = []model.PriceTier{}
	for rows.Next() {
		var t model.PriceTier
		err = rows.Scan(&t.MinParticipants, &t.UnitPrice)
		if err != nil {
			return model.Campaign{}, fmt.Errorf("scan price tier: %w", err)
		}
		c.Tiers = append(c.Tiers, t)
	}
	err = rows.Err()
	if err != nil {
		return model.Campaign{}, fmt.Errorf("read price tiers: %w", err)
	}

	return c, nil
}

func (r *CampaignRepository) List(ctx context.Context, f ListFilter) ([]model.Campaign, error) {
	query := `
        SELECT
            id,
            title,
            description,
            type,
            creator_id,
            min_participants,
            max_participants,
            base_price,
            deadline,
            status,
            created_at
        FROM campaigns
        WHERE ($1 = '' OR status = $1)
          AND ($2 = '' OR type = $2)
        ORDER BY created_at DESC, id
        LIMIT $3 OFFSET $4
    `

	rows, err := r.pool.Query(
		ctx,
		query,
		f.Status,
		f.Type,
		f.Limit,
		f.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	campaigns := make([]model.Campaign, 0)
	campaignIDs := make([]uuid.UUID, 0)

	for rows.Next() {
		var c model.Campaign

		err := rows.Scan(
			&c.ID,
			&c.Title,
			&c.Description,
			&c.Type,
			&c.CreatorID,
			&c.MinParticipants,
			&c.MaxParticipants,
			&c.BasePrice,
			&c.Deadline,
			&c.Status,
			&c.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		campaigns = append(campaigns, c)
		campaignIDs = append(campaignIDs, c.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(campaigns) == 0 {
		return campaigns, nil
	}

	tierQuery := `
		SELECT
			campaign_id,
			min_participants,
			unit_price
		FROM price_tiers
		WHERE campaign_id = ANY($1)
		ORDER BY campaign_id, min_participants
	`

	tierRows, err := r.pool.Query(
		ctx,
		tierQuery,
		campaignIDs,
	)
	if err != nil {
		return nil, err
	}
	defer tierRows.Close()

	tiersByCampaign := make(
		map[uuid.UUID][]model.PriceTier,
	)

	for tierRows.Next() {
		var campaignID uuid.UUID
		var tier model.PriceTier

		err := tierRows.Scan(
			&campaignID,
			&tier.MinParticipants,
			&tier.UnitPrice,
		)
		if err != nil {
			return nil, err
		}

		tiersByCampaign[campaignID] = append(
			tiersByCampaign[campaignID],
			tier,
		)
	}

	if err := tierRows.Err(); err != nil {
		return nil, err
	}

	for i := range campaigns {
		tiers := tiersByCampaign[campaigns[i].ID]

		if tiers == nil {
			tiers = make([]model.PriceTier, 0)
		}

		campaigns[i].Tiers = tiers
	}

	return campaigns, nil
}

func (r *CampaignRepository) Cancel(
	ctx context.Context,
	campaignID, actorID uuid.UUID,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin cancel transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var creatorID uuid.UUID
	var status model.CampaignStatus

	query := `
        SELECT creator_id, status
        FROM campaigns
        WHERE id = $1
        FOR UPDATE
    `

	err = tx.QueryRow(ctx, query, campaignID).Scan(
		&creatorID,
		&status,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("lock campaign: %w", err)
	}

	if creatorID != actorID {
		return ErrCampaignForbidden
	}

	if status != model.StatusOpen {
		return ErrCampaignNotOpen
	}

	updateQuery := `
        UPDATE campaigns
        SET status = $1
        WHERE id = $2
    `

	_, err = tx.Exec(
		ctx,
		updateQuery,
		model.StatusCancelled,
		campaignID,
	)

	if err != nil {
		return fmt.Errorf("cancel campaign: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit cancel transaction: %w", err)
	}

	return nil
}
