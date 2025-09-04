package handlers

import (
	"net/http"
	"rewards-engine/internal/repositories/interfaces"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	categoryRepo interfaces.CategoryRepository
	tierRepo     interfaces.TierRepository
}

func NewAdminHandler(categoryRepo interfaces.CategoryRepository, tierRepo interfaces.TierRepository) *AdminHandler {
	return &AdminHandler{
		categoryRepo: categoryRepo,
		tierRepo:     tierRepo,
	}
}

func (h *AdminHandler) GetCategories(c *gin.Context) {
	categories, err := h.categoryRepo.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get categories"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"categories": categories,
	})
}

func (h *AdminHandler) GetTiers(c *gin.Context) {
	tiers, err := h.tierRepo.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get tiers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tiers": tiers,
	})
}

func (h *AdminHandler) UpdateCategory(c *gin.Context) {
	categoryID := c.Param("id")
	
	category, err := h.categoryRepo.GetByID(c.Request.Context(), categoryID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		return
	}

	var updateReq struct {
		IsBonusActive bool `json:"is_bonus_active"`
	}

	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	category.IsBonusActive = updateReq.IsBonusActive

	if err := h.categoryRepo.Update(c.Request.Context(), category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update category"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "category updated successfully",
		"category": category,
	})
}