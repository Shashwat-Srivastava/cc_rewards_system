package handlers

import (
	"encoding/json"
	"net/http"
	"rewards-engine/internal/models"
	"rewards-engine/internal/services"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type TransactionHandler struct {
	processor *services.TransactionProcessor
	validator *validator.Validate
}

func NewTransactionHandler(processor *services.TransactionProcessor) *TransactionHandler {
	return &TransactionHandler{
		processor: processor,
		validator: validator.New(),
	}
}

func (h *TransactionHandler) ProcessTransaction(c *gin.Context) {
	var req models.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	transaction := &models.Transaction{
		ID:            uuid.New().String(),
		CustomerID:    req.CustomerID,
		MerchantID:    req.MerchantID,
		Amount:        req.Amount,
		Currency:      req.Currency,
		CategoryID:    req.CategoryID,
		ExternalTxnID: req.ExternalTxnID,
		Timestamp:     time.Now(),
		Status:        "pending",
	}

	if req.Metadata != nil {
		metadataJSON, _ := json.Marshal(req.Metadata)
		transaction.Metadata = string(metadataJSON)
	}

	if err := h.processor.ProcessTransaction(c.Request.Context(), transaction); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "processing failed"})
		return
	}

	c.JSON(http.StatusAccepted, models.TransactionResponse{
		TransactionID: transaction.ID,
		Status:        "accepted",
		Message:       "Transaction accepted for processing",
		ProcessedAt:   time.Now(),
	})
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	transactionID := c.Param("id")
	
	// This would typically get from transaction repository
	// For demo purposes, return a simple response
	c.JSON(http.StatusOK, gin.H{
		"transaction_id": transactionID,
		"status":        "processed",
		"message":       "Transaction found",
	})
}