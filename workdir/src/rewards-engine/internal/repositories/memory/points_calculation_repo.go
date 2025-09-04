package memory

import (
	"context"
	"fmt"
	"rewards-engine/internal/models"
	"sync"
)

type PointsCalculationRepository struct {
	mu            sync.RWMutex
	calculations  map[string]*models.PointsCalculation
	byTransaction map[string]*models.PointsCalculation
	byCustomer    map[string][]*models.PointsCalculation
}

func NewPointsCalculationRepository() *PointsCalculationRepository {
	return &PointsCalculationRepository{
		calculations:  make(map[string]*models.PointsCalculation),
		byTransaction: make(map[string]*models.PointsCalculation),
		byCustomer:    make(map[string][]*models.PointsCalculation),
	}
}

func (r *PointsCalculationRepository) Create(ctx context.Context, calc *models.PointsCalculation) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.calculations[calc.ID] = calc
	r.byTransaction[calc.TransactionID] = calc
	r.byCustomer[calc.CustomerID] = append(r.byCustomer[calc.CustomerID], calc)

	return nil
}

func (r *PointsCalculationRepository) GetByTransactionID(ctx context.Context, transactionID string) (*models.PointsCalculation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	calc, exists := r.byTransaction[transactionID]
	if !exists {
		return nil, fmt.Errorf("points calculation not found for transaction: %s", transactionID)
	}

	return calc, nil
}

func (r *PointsCalculationRepository) GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*models.PointsCalculation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	calculations := r.byCustomer[customerID]
	if len(calculations) == 0 {
		return []*models.PointsCalculation{}, nil
	}

	start := offset
	if start >= len(calculations) {
		return []*models.PointsCalculation{}, nil
	}

	end := start + limit
	if end > len(calculations) {
		end = len(calculations)
	}

	return calculations[start:end], nil
}