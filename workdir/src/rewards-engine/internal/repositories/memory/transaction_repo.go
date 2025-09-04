package memory

import (
	"context"
	"fmt"
	"rewards-engine/internal/models"
	"sync"
	"time"
)

type TransactionRepository struct {
	mu           sync.RWMutex
	transactions map[string]*models.Transaction
	byCustomer   map[string][]*models.Transaction
	byExternal   map[string]*models.Transaction
}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{
		transactions: make(map[string]*models.Transaction),
		byCustomer:   make(map[string][]*models.Transaction),
		byExternal:   make(map[string]*models.Transaction),
	}
}

func (r *TransactionRepository) Create(ctx context.Context, transaction *models.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	transaction.CreatedAt = time.Now()
	transaction.UpdatedAt = time.Now()

	r.transactions[transaction.ID] = transaction
	r.byCustomer[transaction.CustomerID] = append(r.byCustomer[transaction.CustomerID], transaction)
	r.byExternal[transaction.ExternalTxnID] = transaction

	return nil
}

func (r *TransactionRepository) GetByID(ctx context.Context, id string) (*models.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	transaction, exists := r.transactions[id]
	if !exists {
		return nil, fmt.Errorf("transaction not found: %s", id)
	}

	return transaction, nil
}

func (r *TransactionRepository) GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*models.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	transactions := r.byCustomer[customerID]
	if len(transactions) == 0 {
		return []*models.Transaction{}, nil
	}

	start := offset
	if start >= len(transactions) {
		return []*models.Transaction{}, nil
	}

	end := start + limit
	if end > len(transactions) {
		end = len(transactions)
	}

	return transactions[start:end], nil
}

func (r *TransactionRepository) Update(ctx context.Context, transaction *models.Transaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.transactions[transaction.ID]; !exists {
		return fmt.Errorf("transaction not found: %s", transaction.ID)
	}

	transaction.UpdatedAt = time.Now()
	r.transactions[transaction.ID] = transaction

	return nil
}

func (r *TransactionRepository) GetByExternalID(ctx context.Context, externalID string) (*models.Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	transaction, exists := r.byExternal[externalID]
	if !exists {
		return nil, fmt.Errorf("transaction not found with external ID: %s", externalID)
	}

	return transaction, nil
}