package handlers

import (
	"net/http"
	"rewards-engine/internal/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PointsHandler struct {
	pointsLedger *services.PointsLedgerService
}

func NewPointsHandler(pointsLedger *services.PointsLedgerService) *PointsHandler {
	return &PointsHandler{
		pointsLedger: pointsLedger,
	}
}

func (h *PointsHandler) GetPointsBalance(c *gin.Context) {
	customerID := c.Param("customerId")

	balance, err := h.pointsLedger.GetPointsBalance(c.Request.Context(), customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get points balance"})
		return
	}

	c.JSON(http.StatusOK, balance)
}

func (h *PointsHandler) GetPointsHistory(c *gin.Context) {
	customerID := c.Param("customerId")
	
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	history, err := h.pointsLedger.GetPointsHistory(c.Request.Context(), customerID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get points history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"customer_id": customerID,
		"history":     history,
		"limit":       limit,
		"offset":      offset,
	})
}