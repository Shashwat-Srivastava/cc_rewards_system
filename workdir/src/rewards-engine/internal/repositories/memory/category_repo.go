package memory

import (
	"context"
	"fmt"
	"rewards-engine/internal/models"
	"sync"
	"time"
)

type CategoryRepository struct {
	mu         sync.RWMutex
	categories map[string]*models.Category
}

func NewCategoryRepository() *CategoryRepository {
	return &CategoryRepository{
		categories: make(map[string]*models.Category),
	}
}

func (r *CategoryRepository) GetAll(ctx context.Context) ([]*models.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	categories := make([]*models.Category, 0, len(r.categories))
	for _, category := range r.categories {
		if category.IsActive {
			categories = append(categories, category)
		}
	}

	return categories, nil
}

func (r *CategoryRepository) GetByID(ctx context.Context, id string) (*models.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	category, exists := r.categories[id]
	if !exists {
		return nil, fmt.Errorf("category not found: %s", id)
	}

	return category, nil
}

func (r *CategoryRepository) Create(ctx context.Context, category *models.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()
	r.categories[category.ID] = category

	return nil
}

func (r *CategoryRepository) Update(ctx context.Context, category *models.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.categories[category.ID]; !exists {
		return fmt.Errorf("category not found: %s", category.ID)
	}

	category.UpdatedAt = time.Now()
	r.categories[category.ID] = category

	return nil
}

func (r *CategoryRepository) GetActiveBonusCategories(ctx context.Context) ([]*models.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	now := time.Now()
	categories := make([]*models.Category, 0)

	for _, category := range r.categories {
		if category.IsActive && category.IsBonusActive &&
			now.After(category.BonusStartDate) && now.Before(category.BonusEndDate) {
			categories = append(categories, category)
		}
	}

	return categories, nil
}