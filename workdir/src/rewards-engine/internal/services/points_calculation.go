package services

import (
	"context"
	"fmt"
	"rewards-engine/internal/models"
	"rewards-engine/internal/repositories/interfaces"
	"time"

	"github.com/google/uuid"
)

type PointsCalculationStrategy interface {
	Calculate(ctx context.Context, transaction *models.Transaction, category *models.Category, tier *models.Tier) (*models.PointsCalculation, error)
}

type StandardPointsCalculationStrategy struct{}

func (s *StandardPointsCalculationStrategy) Calculate(ctx context.Context, transaction *models.Transaction, category *models.Category, tier *models.Tier) (*models.PointsCalculation, error) {
	basePoints := int(transaction.Amount) // 1 point per dollar

	// Apply category multiplier
	multiplier := category.BaseMultiplier
	if category.IsBonusActive {
		multiplier = category.BonusMultiplier
	}
	categoryBonus := int(float64(basePoints) * (multiplier - 1))

	// Apply tier multiplier
	tierBonus := int(float64(basePoints) * (tier.PointsMultiplier - 1))

	totalPoints := basePoints + categoryBonus + tierBonus

	return &models.PointsCalculation{
		ID:            uuid.New().String(),
		TransactionID: transaction.ID,
		CustomerID:    transaction.CustomerID,
		BasePoints:    basePoints,
		CategoryBonus: categoryBonus,
		TierBonus:     tierBonus,
		PromoBonus:    0, // No promo bonus in this implementation
		TotalPoints:   totalPoints,
		Multiplier:    multiplier * tier.PointsMultiplier,
		CalculatedAt:  time.Now(),
	}, nil
}

type PointsCalculationService struct {
	strategy        PointsCalculationStrategy
	categoryRepo    interfaces.CategoryRepository
	tierRepo        interfaces.TierRepository
	customerTierRepo interfaces.CustomerTierRepository
	calculationRepo interfaces.PointsCalculationRepository
}

func NewPointsCalculationService(
	categoryRepo interfaces.CategoryRepository,
	tierRepo interfaces.TierRepository,
	customerTierRepo interfaces.CustomerTierRepository,
	calculationRepo interfaces.PointsCalculationRepository,
) *PointsCalculationService {
	return &PointsCalculationService{
		strategy:        &StandardPointsCalculationStrategy{},
		categoryRepo:    categoryRepo,
		tierRepo:        tierRepo,
		customerTierRepo: customerTierRepo,
		calculationRepo: calculationRepo,
	}
}

func (pcs *PointsCalculationService) CalculatePoints(ctx context.Context, transaction *models.Transaction) (*models.PointsCalculation, error) {
	// Get category
	category, err := pcs.categoryRepo.GetByID(ctx, transaction.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	// Get customer tier
	customerTier, err := pcs.customerTierRepo.GetByCustomerID(ctx, transaction.CustomerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer tier: %w", err)
	}

	// Get tier details
	tier, err := pcs.tierRepo.GetByID(ctx, customerTier.TierID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tier: %w", err)
	}

	// Calculate points using strategy
	calculation, err := pcs.strategy.Calculate(ctx, transaction, category, tier)
	if err != nil {
		return nil, fmt.Errorf("points calculation failed: %w", err)
	}

	// Store calculation
	if err := pcs.calculationRepo.Create(ctx, calculation); err != nil {
		return nil, fmt.Errorf("failed to store calculation: %w", err)
	}

	return calculation, nil
}