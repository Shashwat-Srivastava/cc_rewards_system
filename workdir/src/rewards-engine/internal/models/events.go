package models

import "time"

type TransactionProcessedEvent struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	Timestamp     time.Time `json:"timestamp"`
	CustomerID    string    `json:"customer_id"`
	TransactionID string    `json:"transaction_id"`
	Amount        float64   `json:"amount"`
	CategoryID    string    `json:"category_id"`
	PointsEarned  int       `json:"points_earned"`
	Version       string    `json:"version"`
}

type TierChangedEvent struct {
	EventID         string    `json:"event_id"`
	EventType       string    `json:"event_type"`
	Timestamp       time.Time `json:"timestamp"`
	CustomerID      string    `json:"customer_id"`
	PreviousTier    string    `json:"previous_tier"`
	NewTier         string    `json:"new_tier"`
	QualifyingSpend float64   `json:"qualifying_spend"`
	Version         string    `json:"version"`
}

type PointsEarnedEvent struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	Timestamp     time.Time `json:"timestamp"`
	CustomerID    string    `json:"customer_id"`
	TransactionID string    `json:"transaction_id"`
	PointsEarned  int       `json:"points_earned"`
	NewBalance    int       `json:"new_balance"`
	Version       string    `json:"version"`
}