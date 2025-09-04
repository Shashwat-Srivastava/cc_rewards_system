package tests

import (
	"context"
	"rewards-engine/internal/models"
	"rewards-engine/internal/repositories/memory"
	"rewards-engine/internal/services"
	"testing"

	"github.com/google/uuid"
)

func TestTransactionProcessing(t *testing.T) {
	// Setup repositories
	categoryRepo := memory.NewCategoryRepository()
	tierRepo := memory.NewTierRepository()
	customerTierRepo := memory.NewCustomerTierRepository()
	pointsCalculationRepo := memory.NewPointsCalculationRepository()

	// Seed test data
	if err := memory.SeedData(categoryRepo, tierRepo, customerTierRepo); err != nil {
		t.Fatalf("Failed to seed data: %v", err)
	}

	// Setup services
	pointsCalcService := services.NewPointsCalculationService(
		categoryRepo, tierRepo, customerTierRepo, pointsCalculationRepo,
	)

	// Test points calculation
	transaction := &models.Transaction{
		ID:         uuid.New().String(),
		CustomerID: uuid.New().String(),
		Amount:     100.0,
		CategoryID: "dining",
	}

	// Create customer tier for test
	customerTier := &models.CustomerTier{
		ID:         uuid.New().String(),
		CustomerID: transaction.CustomerID,
		TierID:     "bronze",
		IsActive:   true,
	}
	customerTierRepo.Create(context.Background(), customerTier)

	// Test calculation
	calc, err := pointsCalcService.CalculatePoints(context.Background(), transaction)
	if err != nil {
		t.Fatalf("Points calculation failed: %v", err)
	}

	if calc.BasePoints != 100 {
		t.Errorf("Expected 100 base points, got %d", calc.BasePoints)
	}

	if calc.TotalPoints <= calc.BasePoints {
		t.Errorf("Expected total points to be greater than base points due to multipliers")
	}

	t.Logf("✅ Test passed: Base points: %d, Total points: %d", calc.BasePoints, calc.TotalPoints)
}

func BenchmarkPointsCalculation(b *testing.B) {
	// Setup
	categoryRepo := memory.NewCategoryRepository()
	tierRepo := memory.NewTierRepository()
	customerTierRepo := memory.NewCustomerTierRepository()
	pointsCalculationRepo := memory.NewPointsCalculationRepository()

	memory.SeedData(categoryRepo, tierRepo, customerTierRepo)

	service := services.NewPointsCalculationService(
		categoryRepo, tierRepo, customerTierRepo, pointsCalculationRepo,
	)

	transaction := &models.Transaction{
		ID:         uuid.New().String(),
		CustomerID: uuid.New().String(),
		Amount:     100.0,
		CategoryID: "dining",
	}

	customerTier := &models.CustomerTier{
		ID:         uuid.New().String(),
		CustomerID: transaction.CustomerID,
		TierID:     "bronze",
		IsActive:   true,
	}
	customerTierRepo.Create(context.Background(), customerTier)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			transaction.ID = uuid.New().String()
			service.CalculatePoints(context.Background(), transaction)
		}
	})
}