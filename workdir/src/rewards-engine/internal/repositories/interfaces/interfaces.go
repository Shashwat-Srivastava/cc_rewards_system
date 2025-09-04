package interfaces

import (
	"context"
	"rewards-engine/internal/models"
)

type TransactionRepository interface {
	Create(ctx context.Context, transaction *models.Transaction) error
	GetByID(ctx context.Context, id string) (*models.Transaction, error)
	GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*models.Transaction, error)
	Update(ctx context.Context, transaction *models.Transaction) error
	GetByExternalID(ctx context.Context, externalID string) (*models.Transaction, error)
}

type PointsCalculationRepository interface {
	Create(ctx context.Context, calc *models.PointsCalculation) error
	GetByTransactionID(ctx context.Context, transactionID string) (*models.PointsCalculation, error)
	GetByCustomerID(ctx context.Context, customerID string, limit, offset int) ([]*models.PointsCalculation, error)
}

type CategoryRepository interface {
	GetAll(ctx context.Context) ([]*models.Category, error)
	GetByID(ctx context.Context, id string) (*models.Category, error)
	Create(ctx context.Context, category *models.Category) error
	Update(ctx context.Context, category *models.Category) error
	GetActiveBonusCategories(ctx context.Context) ([]*models.Category, error)
}

type TierRepository interface {
	GetAll(ctx context.Context) ([]*models.Tier, error)
	GetByID(ctx context.Context, id string) (*models.Tier, error)
	GetBySpendAmount(ctx context.Context, spendAmount float64) (*models.Tier, error)
}

type CustomerTierRepository interface {
	GetByCustomerID(ctx context.Context, customerID string) (*models.CustomerTier, error)
	Create(ctx context.Context, customerTier *models.CustomerTier) error
	Update(ctx context.Context, customerTier *models.CustomerTier) error
	UpdateSpend(ctx context.Context, customerID string, additionalSpend float64) error
}

type PointsLedgerRepository interface {
	Create(ctx context.Context, ledger *models.PointsLedger) error
	GetBalance(ctx context.Context, customerID string) (int, error)
	GetHistory(ctx context.Context, customerID string, limit, offset int) ([]*models.PointsLedger, error)
	UpdateBalance(ctx context.Context, customerID string, points int, txnType, refID, refType string) error
}