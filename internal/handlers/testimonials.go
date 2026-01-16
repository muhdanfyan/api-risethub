package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/muhdanfyan/api-risethub/internal/database"
	"github.com/muhdanfyan/api-risethub/internal/models"
)

type TestimonialHandler struct{}

func NewTestimonialHandler() *TestimonialHandler {
	return &TestimonialHandler{}
}

func (h *TestimonialHandler) List(c *gin.Context) {
	var testimonials []models.Testimonial

	query := database.DB.Preload("User")

	// Only show featured by default
	if featured := c.Query("featured"); featured != "false" {
		query = query.Where("is_featured = ?", true)
	}

	if err := query.Order("created_at DESC").Find(&testimonials).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch testimonials"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"testimonials": testimonials})
}

func (h *TestimonialHandler) Create(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var input models.TestimonialInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	testimonial := models.Testimonial{
		UserID:  userID.(uint),
		Content: input.Content,
		Rating:  input.Rating,
	}

	if err := database.DB.Create(&testimonial).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create testimonial"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Testimonial submitted successfully",
		"testimonial": testimonial,
	})
}

func (h *TestimonialHandler) MyTestimonials(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var testimonials []models.Testimonial
	if err := database.DB.Where("user_id = ?", userID).Find(&testimonials).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch testimonials"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"testimonials": testimonials})
}
