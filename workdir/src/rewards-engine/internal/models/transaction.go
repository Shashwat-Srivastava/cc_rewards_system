package models

import "time"

type Transaction struct {
	ID            string    `json:"id" validate:"required,uuid"`
	CustomerID    string    `json:"customer_id" validate:"required,uuid"`
	MerchantID    string    `json:"merchant_id" validate:"required"`
	Amount        float64   `json:"amount" validate:"required,gt=0"`
	Currency      string    `json:"currency" validate:"required,len=3"`
	CategoryID    string    `json:"category_id" validate:"required"`
	Timestamp     time.Time `json:"timestamp" validate:"required"`
	Status        string    `json:"status" validate:"required,oneof=pending processed failed"`
	ExternalTxnID string    `json:"external_txn_id" validate:"required"`
	Metadata      string    `json:"metadata"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TransactionRequest struct {
	CustomerID    string                 `json:"customer_id" validate:"required,uuid"`
	MerchantID    string                 `json:"merchant_id" validate:"required"`
	Amount        float64                `json:"amount" validate:"required,gt=0"`
	Currency      string                 `json:"currency" validate:"required,len=3"`
	CategoryID    string                 `json:"category_id" validate:"required"`
	ExternalTxnID string                 `json:"external_txn_id" validate:"required"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type TransactionResponse struct {
	TransactionID string    `json:"transaction_id"`
	Status        string    `json:"status"`
	Message       string    `json:"message"`
	ProcessedAt   time.Time `json:"processed_at"`
}