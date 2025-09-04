package memory

import (
	"context"
	"rewards-engine/internal/models"
	"time"

	"github.com/google/uuid"
)

func SeedData(
	categoryRepo *CategoryRepository,
	tierRepo *TierRepository,
	customerTierRepo *CustomerTierRepository,
) error {
	ctx := context.Background()

	// Seed Categories
	categories := []*models.Category{
		{
			ID:              "dining",
			Name:            "Dining",
			Description:     "Restaurants and food delivery",
			BaseMultiplier:  2.0,
			BonusMultiplier: 5.0,
			IsBonusActive:   false,
			IsActive:        true,
		},
		{
			ID:              "groceries",
			Name:            "Groceries",
			Description:     "Supermarkets and grocery stores",
			BaseMultiplier:  1.5,
			BonusMultiplier: 3.0,
			IsBonusActive:   true,
			BonusStartDate:  time.Now().AddDate(0, 0, -30),
			BonusEndDate:    time.Now().AddDate(0, 0, 30),
			IsActive:        true,
		},
		{
			ID:              "gas",
			Name:            "Gas Stations",
			Description:     "Fuel and gas stations",
			BaseMultiplier:  1.5,
			BonusMultiplier: 4.0,
			IsBonusActive:   false,
			IsActive:        true,
		},
		{
			ID:              "travel",
			Name:            "Travel",
			Description:     "Airlines, hotels, and travel",
			BaseMultiplier:  3.0,
			BonusMultiplier: 6.0,
			IsBonusActive:   false,
			IsActive:        true,
		},
		{
			ID:              "general",
			Name:            "General",
			Description:     "All other purchases",
			BaseMultiplier:  1.0,
			BonusMultiplier: 1.0,
			IsBonusActive:   false,
			IsActive:        true,
		},
	}

	for _, category := range categories {
		if err := categoryRepo.Create(ctx, category); err != nil {
			return err
		}
	}

	// Seed Tiers
	tiers := []*models.Tier{
		{
			ID:               "bronze",
			Name:             "Bronze",
			Description:      "Entry level tier",
			MinSpend:         0,
			MaxSpend:         5000,
			PointsMultiplier: 1.0,
			BonusMultiplier:  1.0,
			Priority:         1,
			IsActive:         true,
		},
		{
			ID:               "silver",
			Name:             "Silver",
			Description:      "Mid level tier",
			MinSpend:         5000,
			MaxSpend:         15000,
			PointsMultiplier: 1.25,
			BonusMultiplier:  1.1,
			Priority:         2,
			IsActive:         true,
		},
		{
			ID:               "gold",
			Name:             "Gold",
			Description:      "High level tier",
			MinSpend:         15000,
			MaxSpend:         50000,
			PointsMultiplier: 1.5,
			BonusMultiplier:  1.25,
			Priority:         3,
			IsActive:         true,
		},
		{
			ID:               "platinum",
			Name:             "Platinum",
			Description:      "Premium tier",
			MinSpend:         50000,
			MaxSpend:         0, // No upper limit
			PointsMultiplier: 2.0,
			BonusMultiplier:  1.5,
			Priority:         4,
			IsActive:         true,
		},
	}

	for _, tier := range tiers {
		if err := tierRepo.Create(ctx, tier); err != nil {
			return err
		}
	}

	// Seed Sample Customers
	sampleCustomers := []struct {
		customerID string
		tierID     string
		spend      float64
	}{
		{uuid.New().String(), "bronze", 1000},
		{uuid.New().String(), "silver", 8000},
		{uuid.New().String(), "gold", 25000},
		{uuid.New().String(), "platinum", 75000},
	}

	for _, customer := range sampleCustomers {
		customerTier := &models.CustomerTier{
			ID:              uuid.New().String(),
			CustomerID:      customer.customerID,
			TierID:          customer.tierID,
			CurrentSpend:    customer.spend,
			QualifyingSpend: customer.spend,
			TierStartDate:   time.Now().AddDate(0, -6, 0),
			TierEndDate:     time.Now().AddDate(1, 0, 0),
			IsActive:        true,
		}

		if err := customerTierRepo.Create(ctx, customerTier); err != nil {
			return err
		}
	}

	return nil
}