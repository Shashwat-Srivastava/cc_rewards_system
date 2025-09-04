package services

import (
	"context"
	"fmt"
	"rewards-engine/internal/models"
	"rewards-engine/internal/repositories/interfaces"
)

type PointsLedgerService struct {
	ledgerRepo       interfaces.PointsLedgerRepository
	customerTierRepo interfaces.CustomerTierRepository
	tierRepo         interfaces.TierRepository
}

func NewPointsLedgerService(
	ledgerRepo interfaces.PointsLedgerRepository,
	customerTierRepo interfaces.CustomerTierRepository,
	tierRepo interfaces.TierRepository,
) *PointsLedgerService {
	return &PointsLedgerService{
		ledgerRepo:       ledgerRepo,
		customerTierRepo: customerTierRepo,
		tierRepo:         tierRepo,
	}
}

func (pls *PointsLedgerService) AddPoints(ctx context.Context, customerID string, points int, referenceID, referenceType string) error {
	return pls.ledgerRepo.UpdateBalance(ctx, customerID, points, "earned", referenceID, referenceType)
}

func (pls *PointsLedgerService) DeductPoints(ctx context.Context, customerID string, points int, referenceID, referenceType string) error {
	// Check if customer has sufficient balance
	balance, err := pls.ledgerRepo.GetBalance(ctx, customerID)
	if err != nil {
		return fmt.Errorf("failed to get balance: %w", err)
	}

	if balance < points {
		return fmt.Errorf("insufficient points balance: have %d, need %d", balance, points)
	}

	return pls.ledgerRepo.UpdateBalance(ctx, customerID, -points, "redeemed", referenceID, referenceType)
}

func (pls *PointsLedgerService) GetBalance(ctx context.Context, customerID string) (int, error) {
	return pls.ledgerRepo.GetBalance(ctx, customerID)
}

func (pls *PointsLedgerService) GetPointsHistory(ctx context.Context, customerID string, limit, offset int) ([]*models.PointsLedger, error) {
	return pls.ledgerRepo.GetHistory(ctx, customerID, limit, offset)
}

func (pls *PointsLedgerService) GetPointsBalance(ctx context.Context, customerID string) (*models.PointsBalanceResponse, error) {
	// Get current balance
	balance, err := pls.ledgerRepo.GetBalance(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	// Get transaction history to calculate lifetime stats
	history, err := pls.ledgerRepo.GetHistory(ctx, customerID, 1000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to get history: %w", err)
	}

	lifetimeEarned := 0
	lifetimeRedeemed := 0

	for _, entry := range history {
		if entry.TransactionType == "earned" {
			lifetimeEarned += entry.Points
		} else if entry.TransactionType == "redeemed" {
			lifetimeRedeemed += entry.Points
		}
	}

	// Get tier information - create default if not exists
	customerTier, err := pls.customerTierRepo.GetByCustomerID(ctx, customerID)
	if err != nil {
		// Create default Bronze tier for new customer
		allTiers, tierErr := pls.tierRepo.GetAll(ctx)
		if tierErr != nil {
			return nil, fmt.Errorf("failed to get tiers: %w", tierErr)
		}
		
		// Find Bronze tier (lowest priority)
		var defaultTier *models.Tier
		for _, tier := range allTiers {
			if defaultTier == nil || tier.Priority < defaultTier.Priority {
				defaultTier = tier
			}
		}
		
		if defaultTier == nil {
			return nil, fmt.Errorf("no tiers available")
		}
		
		customerTier = &models.CustomerTier{
			CustomerID:      customerID,
			TierID:          defaultTier.ID,
			CurrentSpend:    0,
			QualifyingSpend: 0,
		}
		
		if createErr := pls.customerTierRepo.Create(ctx, customerTier); createErr != nil {
			return nil, fmt.Errorf("failed to create customer tier: %w", createErr)
		}
	}

	tier, err := pls.tierRepo.GetByID(ctx, customerTier.TierID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tier: %w", err)
	}

	// Calculate next tier spend needed
	allTiers, err := pls.tierRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all tiers: %w", err)
	}

	nextTierSpend := float64(0)
	for _, t := range allTiers {
		if t.Priority > tier.Priority {
			nextTierSpend = t.MinSpend - customerTier.QualifyingSpend
			if nextTierSpend < 0 {
				nextTierSpend = 0
			}
			break
		}
	}

	return &models.PointsBalanceResponse{
		CustomerID:       customerID,
		CurrentBalance:   balance,
		LifetimeEarned:   lifetimeEarned,
		LifetimeRedeemed: lifetimeRedeemed,
		TierName:         tier.Name,
		NextTierSpend:    nextTierSpend,
	}, nil
}