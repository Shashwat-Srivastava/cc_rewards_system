package models

import "time"

type Tier struct {
	ID               string    `json:"id" validate:"required"`
	Name             string    `json:"name" validate:"required,min=2,max=30"`
	Description      string    `json:"description" validate:"max=200"`
	MinSpend         float64   `json:"min_spend" validate:"gte=0"`
	MaxSpend         float64   `json:"max_spend" validate:"gte=0"`
	PointsMultiplier float64   `json:"points_multiplier" validate:"gte=1,lte=5"`
	BonusMultiplier  float64   `json:"bonus_multiplier" validate:"gte=1,lte=3"`
	Priority         int       `json:"priority" validate:"gte=1,lte=10"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type CustomerTier struct {
	ID              string    `json:"id" validate:"required,uuid"`
	CustomerID      string    `json:"customer_id" validate:"required,uuid"`
	TierID          string    `json:"tier_id" validate:"required"`
	CurrentSpend    float64   `json:"current_spend" validate:"gte=0"`
	QualifyingSpend float64   `json:"qualifying_spend" validate:"gte=0"`
	TierStartDate   time.Time `json:"tier_start_date"`
	TierEndDate     time.Time `json:"tier_end_date"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}