package models

import "time"

type PointsCalculation struct {
	ID            string    `json:"id" validate:"required,uuid"`
	TransactionID string    `json:"transaction_id" validate:"required,uuid"`
	CustomerID    string    `json:"customer_id" validate:"required,uuid"`
	BasePoints    int       `json:"base_points" validate:"gte=0"`
	CategoryBonus int       `json:"category_bonus" validate:"gte=0"`
	TierBonus     int       `json:"tier_bonus" validate:"gte=0"`
	PromoBonus    int       `json:"promo_bonus" validate:"gte=0"`
	TotalPoints   int       `json:"total_points" validate:"gte=0"`
	Multiplier    float64   `json:"multiplier" validate:"gte=1"`
	CalculatedAt  time.Time `json:"calculated_at"`
}

type PointsLedger struct {
	ID              string    `json:"id" validate:"required,uuid"`
	CustomerID      string    `json:"customer_id" validate:"required,uuid"`
	TransactionType string    `json:"transaction_type" validate:"required,oneof=earned redeemed expired adjusted"`
	Points          int       `json:"points" validate:"required"`
	Balance         int       `json:"balance" validate:"gte=0"`
	ReferenceID     string    `json:"reference_id" validate:"required"`
	ReferenceType   string    `json:"reference_type" validate:"required,oneof=transaction redemption expiration adjustment"`
	ExpirationDate  time.Time `json:"expiration_date"`
	CreatedAt       time.Time `json:"created_at"`
}

type PointsBalanceResponse struct {
	CustomerID       string `json:"customer_id"`
	CurrentBalance   int    `json:"current_balance"`
	LifetimeEarned   int    `json:"lifetime_earned"`
	LifetimeRedeemed int    `json:"lifetime_redeemed"`
	TierName         string `json:"tier_name"`
	NextTierSpend    float64 `json:"next_tier_spend"`
}