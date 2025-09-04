package memory

import (
	"context"
	"fmt"
	"rewards-engine/internal/models"
	"sync"
	"time"
)

type CustomerTierRepository struct {
	mu            sync.RWMutex
	customerTiers map[string]*models.CustomerTier
}

func NewCustomerTierRepository() *CustomerTierRepository {
	return &CustomerTierRepository{
		customerTiers: make(map[string]*models.CustomerTier),
	}
}

func (r *CustomerTierRepository) GetByCustomerID(ctx context.Context, customerID string) (*models.CustomerTier, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	customerTier, exists := r.customerTiers[customerID]
	if !exists {
		return nil, fmt.Errorf("customer tier not found: %s", customerID)
	}

	return customerTier, nil
}

func (r *CustomerTierRepository) Create(ctx context.Context, customerTier *models.CustomerTier) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	customerTier.CreatedAt = time.Now()
	customerTier.UpdatedAt = time.Now()
	r.customerTiers[customerTier.CustomerID] = customerTier

	return nil
}

func (r *CustomerTierRepository) Update(ctx context.Context, customerTier *models.CustomerTier) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.customerTiers[customerTier.CustomerID]; !exists {
		return fmt.Errorf("customer tier not found: %s", customerTier.CustomerID)
	}

	customerTier.UpdatedAt = time.Now()
	r.customerTiers[customerTier.CustomerID] = customerTier

	return nil
}

func (r *CustomerTierRepository) UpdateSpend(ctx context.Context, customerID string, additionalSpend float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	customerTier, exists := r.customerTiers[customerID]
	if !exists {
		return fmt.Errorf("customer tier not found: %s", customerID)
	}

	customerTier.CurrentSpend += additionalSpend
	customerTier.QualifyingSpend += additionalSpend
	customerTier.UpdatedAt = time.Now()

	return nil
}