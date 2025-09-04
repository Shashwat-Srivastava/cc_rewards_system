package services

import (
	"context"
	"fmt"
	"log"
	"rewards-engine/internal/models"
	"rewards-engine/internal/repositories/interfaces"
	"time"

	"github.com/google/uuid"
)

type EventPublisher interface {
	PublishTransactionProcessed(ctx context.Context, event *models.TransactionProcessedEvent) error
	PublishPointsEarned(ctx context.Context, event *models.PointsEarnedEvent) error
	PublishTierChanged(ctx context.Context, event *models.TierChangedEvent) error
}

type RedisClient interface {
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	Del(ctx context.Context, key string) error
}

type TransactionProcessor struct {
	transactionRepo interfaces.TransactionRepository
	pointsCalc      *PointsCalculationService
	tierMgmt        *TierManagementService
	pointsLedger    *PointsLedgerService
	eventPublisher  EventPublisher
	redis           RedisClient
}

func NewTransactionProcessor(
	transactionRepo interfaces.TransactionRepository,
	pointsCalc *PointsCalculationService,
	tierMgmt *TierManagementService,
	pointsLedger *PointsLedgerService,
	eventPublisher EventPublisher,
	redis RedisClient,
) *TransactionProcessor {
	return &TransactionProcessor{
		transactionRepo: transactionRepo,
		pointsCalc:      pointsCalc,
		tierMgmt:        tierMgmt,
		pointsLedger:    pointsLedger,
		eventPublisher:  eventPublisher,
		redis:           redis,
	}
}

func (tp *TransactionProcessor) ProcessTransaction(ctx context.Context, transaction *models.Transaction) error {
	// Idempotency check using Redis
	lockKey := fmt.Sprintf("txn_lock:%s", transaction.ExternalTxnID)
	acquired, err := tp.redis.SetNX(ctx, lockKey, "processing", 5*time.Minute)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	if !acquired {
		return fmt.Errorf("transaction already being processed: %s", transaction.ExternalTxnID)
	}
	defer tp.redis.Del(ctx, lockKey)

	// Check if already processed
	if existing, _ := tp.transactionRepo.GetByExternalID(ctx, transaction.ExternalTxnID); existing != nil {
		return nil // Already processed
	}

	// Validate transaction
	if err := tp.validateTransaction(transaction); err != nil {
		return fmt.Errorf("transaction validation failed: %w", err)
	}

	// Store transaction
	transaction.Status = "processing"
	if err := tp.transactionRepo.Create(ctx, transaction); err != nil {
		return fmt.Errorf("failed to store transaction: %w", err)
	}

	// Process asynchronously for performance (simulated with goroutine)
	go tp.processTransactionAsync(context.Background(), transaction)

	return nil
}

func (tp *TransactionProcessor) processTransactionAsync(ctx context.Context, transaction *models.Transaction) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic in async processing: %v, transaction_id: %s", r, transaction.ID)
		}
	}()

	// Calculate points
	pointsCalc, err := tp.pointsCalc.CalculatePoints(ctx, transaction)
	if err != nil {
		log.Printf("points calculation failed: %v, transaction_id: %s", err, transaction.ID)
		tp.updateTransactionStatus(ctx, transaction.ID, "failed")
		return
	}

	// Update points ledger
	if err := tp.pointsLedger.AddPoints(ctx, transaction.CustomerID, pointsCalc.TotalPoints, transaction.ID, "transaction"); err != nil {
		log.Printf("points ledger update failed: %v, transaction_id: %s", err, transaction.ID)
		tp.updateTransactionStatus(ctx, transaction.ID, "failed")
		return
	}

	// Update tier if needed
	if err := tp.tierMgmt.UpdateCustomerSpend(ctx, transaction.CustomerID, transaction.Amount); err != nil {
		log.Printf("tier update failed: %v, transaction_id: %s", err, transaction.ID)
		// Don't fail transaction for tier update errors
	}

	// Update transaction status
	tp.updateTransactionStatus(ctx, transaction.ID, "processed")

	// Publish events
	tp.publishTransactionEvents(ctx, transaction, pointsCalc)
}

func (tp *TransactionProcessor) validateTransaction(transaction *models.Transaction) error {
	if transaction.Amount <= 0 {
		return fmt.Errorf("invalid transaction amount: %f", transaction.Amount)
	}
	if transaction.CustomerID == "" {
		return fmt.Errorf("customer ID is required")
	}
	if transaction.CategoryID == "" {
		return fmt.Errorf("category ID is required")
	}
	return nil
}

func (tp *TransactionProcessor) updateTransactionStatus(ctx context.Context, transactionID, status string) {
	transaction, err := tp.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		log.Printf("failed to get transaction for status update: %v", err)
		return
	}

	transaction.Status = status
	transaction.UpdatedAt = time.Now()

	if err := tp.transactionRepo.Update(ctx, transaction); err != nil {
		log.Printf("failed to update transaction status: %v", err)
	}
}

func (tp *TransactionProcessor) publishTransactionEvents(ctx context.Context, transaction *models.Transaction, pointsCalc *models.PointsCalculation) {
	// Publish transaction processed event
	txnEvent := &models.TransactionProcessedEvent{
		EventID:       uuid.New().String(),
		EventType:     "transaction-processed",
		Timestamp:     time.Now(),
		CustomerID:    transaction.CustomerID,
		TransactionID: transaction.ID,
		Amount:        transaction.Amount,
		CategoryID:    transaction.CategoryID,
		PointsEarned:  pointsCalc.TotalPoints,
		Version:       "v1",
	}

	if err := tp.eventPublisher.PublishTransactionProcessed(ctx, txnEvent); err != nil {
		log.Printf("failed to publish transaction processed event: %v", err)
	}

	// Publish points earned event
	balance, _ := tp.pointsLedger.GetBalance(ctx, transaction.CustomerID)
	pointsEvent := &models.PointsEarnedEvent{
		EventID:       uuid.New().String(),
		EventType:     "points-earned",
		Timestamp:     time.Now(),
		CustomerID:    transaction.CustomerID,
		TransactionID: transaction.ID,
		PointsEarned:  pointsCalc.TotalPoints,
		NewBalance:    balance,
		Version:       "v1",
	}

	if err := tp.eventPublisher.PublishPointsEarned(ctx, pointsEvent); err != nil {
		log.Printf("failed to publish points earned event: %v", err)
	}
}