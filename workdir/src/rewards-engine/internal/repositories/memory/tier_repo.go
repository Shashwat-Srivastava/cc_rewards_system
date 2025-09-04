package memory

import (
	"context"
	"fmt"
	"rewards-engine/internal/models"
	"sort"
	"sync"
	"time"
)

type TierRepository struct {
	mu    sync.RWMutex
	tiers map[string]*models.Tier
}

func NewTierRepository() *TierRepository {
	return &TierRepository{
		tiers: make(map[string]*models.Tier),
	}
}

func (r *TierRepository) GetAll(ctx context.Context) ([]*models.Tier, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tiers := make([]*models.Tier, 0, len(r.tiers))
	for _, tier := range r.tiers {
		if tier.IsActive {
			tiers = append(tiers, tier)
		}
	}

	// Sort by priority
	sort.Slice(tiers, func(i, j int) bool {
		return tiers[i].Priority < tiers[j].Priority
	})

	return tiers, nil
}

func (r *TierRepository) GetByID(ctx context.Context, id string) (*models.Tier, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tier, exists := r.tiers[id]
	if !exists {
		return nil, fmt.Errorf("tier not found: %s", id)
	}

	return tier, nil
}

func (r *TierRepository) GetBySpendAmount(ctx context.Context, spendAmount float64) (*models.Tier, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matchedTier *models.Tier
	for _, tier := range r.tiers {
		if tier.IsActive && spendAmount >= tier.MinSpend && 
		   (tier.MaxSpend == 0 || spendAmount < tier.MaxSpend) {
			if matchedTier == nil || tier.Priority > matchedTier.Priority {
				matchedTier = tier
			}
		}
	}

	if matchedTier == nil {
		return nil, fmt.Errorf("no tier found for spend amount: %.2f", spendAmount)
	}

	return matchedTier, nil
}

func (r *TierRepository) Create(ctx context.Context, tier *models.Tier) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tier.CreatedAt = time.Now()
	tier.UpdatedAt = time.Now()
	r.tiers[tier.ID] = tier

	return nil
}