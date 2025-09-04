package models

import "time"

type Category struct {
	ID              string    `json:"id" validate:"required"`
	Name            string    `json:"name" validate:"required,min=2,max=50"`
	Description     string    `json:"description" validate:"max=200"`
	BaseMultiplier  float64   `json:"base_multiplier" validate:"gte=1,lte=10"`
	BonusMultiplier float64   `json:"bonus_multiplier" validate:"gte=1,lte=20"`
	IsBonusActive   bool      `json:"is_bonus_active"`
	BonusStartDate  time.Time `json:"bonus_start_date"`
	BonusEndDate    time.Time `json:"bonus_end_date"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}