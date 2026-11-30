package service

import "github.com/amirali-esmaili83/groupbuy/services/campaign/internal/model"

func UnitPrice(basePrice int64, tiers []model.PriceTier, participants int) int64 {
	price := basePrice

	for _, tier := range tiers {
		if participants < tier.MinParticipants {
			break
		}

		price = tier.UnitPrice
	}

	return price
}
