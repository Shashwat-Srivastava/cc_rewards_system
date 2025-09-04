package main

import (
	"fmt"
	"log"
	"rewards-engine/internal/config"
	"rewards-engine/internal/handlers"
	"rewards-engine/internal/mocks"
	"rewards-engine/internal/repositories/memory"
	"rewards-engine/internal/server"
	"rewards-engine/internal/services"
)

func main() {
	log.Println("Starting Rewards Engine...")

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize repositories
	transactionRepo := memory.NewTransactionRepository()
	categoryRepo := memory.NewCategoryRepository()
	tierRepo := memory.NewTierRepository()
	customerTierRepo := memory.NewCustomerTierRepository()
	pointsLedgerRepo := memory.NewPointsLedgerRepository()
	pointsCalculationRepo := memory.NewPointsCalculationRepository()

	// Seed data
	if err := memory.SeedData(categoryRepo, tierRepo, customerTierRepo); err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}

	// Initialize mocks
	eventPublisher := mocks.NewInMemoryEventPublisher()
	redisClient := mocks.NewInMemoryRedisClient()

	// Initialize services
	pointsCalcService := services.NewPointsCalculationService(
		categoryRepo,
		tierRepo,
		customerTierRepo,
		pointsCalculationRepo,
	)

	tierMgmtService := services.NewTierManagementService(
		tierRepo,
		customerTierRepo,
	)

	pointsLedgerService := services.NewPointsLedgerService(
		pointsLedgerRepo,
		customerTierRepo,
		tierRepo,
	)

	transactionProcessor := services.NewTransactionProcessor(
		transactionRepo,
		pointsCalcService,
		tierMgmtService,
		pointsLedgerService,
		eventPublisher,
		redisClient,
	)

	// Initialize handlers
	transactionHandler := handlers.NewTransactionHandler(transactionProcessor)
	pointsHandler := handlers.NewPointsHandler(pointsLedgerService)
	healthHandler := handlers.NewHealthHandler()
	adminHandler := handlers.NewAdminHandler(categoryRepo, tierRepo)

	// Setup router
	router := server.SetupRouter(
		transactionHandler,
		pointsHandler,
		healthHandler,
		adminHandler,
	)

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	log.Printf("Demo UI available at: http://localhost%s", addr)
	log.Printf("API endpoints available at: http://localhost%s/api/v1", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}