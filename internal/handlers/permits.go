package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/muhdanfyan/api-risethub/internal/database"
	"github.com/muhdanfyan/api-risethub/internal/models"
)

type PermitHandler struct{}

func NewPermitHandler() *PermitHandler {
	return &PermitHandler{}
}

func (h *PermitHandler) List(c *gin.Context) {
	userID, _ := c.Get("user_id")
	userRole, _ := c.Get("user_role")

	var permits []models.ResearchPermit

	query := database.DB.Preload("Location").Preload("User")

	// Admin can see all, others see only their own
	if userRole != "admin" {
		query = query.Where("user_id = ?", userID)
	}

	// Filter by status
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&permits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch permits"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"permits": permits})
}

func (h *PermitHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	userRole, _ := c.Get("user_role")

	var permit models.ResearchPermit
	query := database.DB.Preload("Location").Preload("User")

	if err := query.First(&permit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permit not found"})
		return
	}

	// Check ownership (unless admin)
	if userRole != "admin" && permit.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"permit": permit})
}

func (h *PermitHandler) Create(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var input models.PermitCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if location exists
	var location models.ResearchLocation
	if err := database.DB.First(&location, input.LocationID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Location not found"})
		return
	}

	permit := models.ResearchPermit{
		UserID:         userID.(uint),
		LocationID:     input.LocationID,
		Title:          input.Title,
		Description:    input.Description,
		KTPURL:         input.KTPURL,
		ProposalURL:    input.ProposalURL,
		CoverLetterURL: input.CoverLetterURL,
		Status:         "pending",
		SubmittedAt:    time.Now(),
	}

	if err := database.DB.Create(&permit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create permit"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Permit submitted successfully",
		"permit":  permit,
	})
}

func (h *PermitHandler) Update(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	var permit models.ResearchPermit
	if err := database.DB.First(&permit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permit not found"})
		return
	}

	// Only owner can update, and only if pending
	if permit.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	if permit.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Can only update pending permits"})
		return
	}

	var input models.PermitCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	permit.Title = input.Title
	permit.Description = input.Description
	permit.KTPURL = input.KTPURL
	permit.ProposalURL = input.ProposalURL
	permit.CoverLetterURL = input.CoverLetterURL

	if err := database.DB.Save(&permit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update permit"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Permit updated successfully",
		"permit":  permit,
	})
}

func (h *PermitHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")

	var permit models.ResearchPermit
	if err := database.DB.First(&permit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permit not found"})
		return
	}

	var input models.PermitStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	permit.Status = input.Status
	permit.ReviewerNotes = input.ReviewerNotes
	permit.ReviewedAt = &now

	if err := database.DB.Save(&permit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update permit status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Permit status updated successfully",
		"permit":  permit,
	})
}

func (h *PermitHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	var permit models.ResearchPermit
	if err := database.DB.First(&permit, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Permit not found"})
		return
	}

	// Only owner can delete, and only if pending
	if permit.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	if permit.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Can only cancel pending permits"})
		return
	}

	if err := database.DB.Delete(&permit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete permit"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Permit cancelled successfully"})
}
