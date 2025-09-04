package services

import (
	"context"
	"fmt"
	"rewards-engine/internal/models"
	"rewards-engine/internal/repositories/interfaces"
)

type TierManagementService struct {
	tierRepo         interfaces.TierRepository
	customerTierRepo interfaces.CustomerTierRepository
}

func NewTierManagementService(
	tierRepo interfaces.TierRepository,
	customerTierRepo interfaces.CustomerTierRepository,
) *TierManagementService {
	return &TierManagementService{
		tierRepo:         tierRepo,
		customerTierRepo: customerTierRepo,
	}
}

func (tms *TierManagementService) UpdateCustomerSpend(ctx context.Context, customerID string, additionalSpend float64) error {
	// Update spend
	if err := tms.customerTierRepo.UpdateSpend(ctx, customerID, additionalSpend); err != nil {
		return fmt.Errorf("failed to update customer spend: %w", err)
	}

	// Check for tier upgrade
	customerTier, err := tms.customerTierRepo.GetByCustomerID(ctx, customerID)
	if err != nil {
		return fmt.Errorf("failed to get customer tier: %w", err)
	}

	// Find appropriate tier for current spend
	newTier, err := tms.tierRepo.GetBySpendAmount(ctx, customerTier.QualifyingSpend)
	if err != nil {
		return fmt.Errorf("failed to find tier for spend amount: %w", err)
	}

	// Update tier if changed
	if newTier.ID != customerTier.TierID {
		customerTier.TierID = newTier.ID
		if err := tms.customerTierRepo.Update(ctx, customerTier); err != nil {
			return fmt.Errorf("failed to update customer tier: %w", err)
		}
	}

	return nil
}

func (tms *TierManagementService) GetCustomerTierInfo(ctx context.Context, customerID string) (*models.CustomerTier, *models.Tier, error) {
	customerTier, err := tms.customerTierRepo.GetByCustomerID(ctx, customerID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get customer tier: %w", err)
	}

	tier, err := tms.tierRepo.GetByID(ctx, customerTier.TierID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get tier details: %w", err)
	}

	return customerTier, tier, nil
}

func (tms *TierManagementService) GetNextTierInfo(ctx context.Context, customerID string) (*models.Tier, float64, error) {
	customerTier, err := tms.customerTierRepo.GetByCustomerID(ctx, customerID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get customer tier: %w", err)
	}

	allTiers, err := tms.tierRepo.GetAll(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get all tiers: %w", err)
	}

	currentTier, err := tms.tierRepo.GetByID(ctx, customerTier.TierID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get current tier: %w", err)
	}

	// Find next tier
	for _, tier := range allTiers {
		if tier.Priority > currentTier.Priority {
			spendNeeded := tier.MinSpend - customerTier.QualifyingSpend
			if spendNeeded < 0 {
				spendNeeded = 0
			}
			return tier, spendNeeded, nil
		}
	}

	// Already at highest tier
	return nil, 0, nil
}