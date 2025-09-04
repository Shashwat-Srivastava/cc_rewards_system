package memory

import (
	"context"
	"rewards-engine/internal/models"
	"sync"
	"time"

	"github.com/google/uuid"
)

type PointsLedgerRepository struct {
	mu      sync.RWMutex
	ledgers map[string][]*models.PointsLedger
	balances map[string]int
}

func NewPointsLedgerRepository() *PointsLedgerRepository {
	return &PointsLedgerRepository{
		ledgers:  make(map[string][]*models.PointsLedger),
		balances: make(map[string]int),
	}
}

func (r *PointsLedgerRepository) Create(ctx context.Context, ledger *models.PointsLedger) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	ledger.CreatedAt = time.Now()
	r.ledgers[ledger.CustomerID] = append(r.ledgers[ledger.CustomerID], ledger)

	return nil
}

func (r *PointsLedgerRepository) GetBalance(ctx context.Context, customerID string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	balance, exists := r.balances[customerID]
	if !exists {
		return 0, nil
	}

	return balance, nil
}

func (r *PointsLedgerRepository) GetHistory(ctx context.Context, customerID string, limit, offset int) ([]*models.PointsLedger, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ledgers := r.ledgers[customerID]
	if len(ledgers) == 0 {
		return []*models.PointsLedger{}, nil
	}

	start := offset
	if start >= len(ledgers) {
		return []*models.PointsLedger{}, nil
	}

	end := start + limit
	if end > len(ledgers) {
		end = len(ledgers)
	}

	return ledgers[start:end], nil
}

func (r *PointsLedgerRepository) UpdateBalance(ctx context.Context, customerID string, points int, txnType, refID, refType string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	currentBalance := r.balances[customerID]
	newBalance := currentBalance + points

	if newBalance < 0 {
		newBalance = 0
	}

	r.balances[customerID] = newBalance

	// Create ledger entry
	ledger := &models.PointsLedger{
		ID:              uuid.New().String(),
		CustomerID:      customerID,
		TransactionType: txnType,
		Points:          points,
		Balance:         newBalance,
		ReferenceID:     refID,
		ReferenceType:   refType,
		ExpirationDate:  time.Now().AddDate(2, 0, 0), // 2 years expiry
		CreatedAt:       time.Now(),
	}

	r.ledgers[customerID] = append(r.ledgers[customerID], ledger)

	return nil
}