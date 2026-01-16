package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/muhdanfyan/api-risethub/internal/database"
	"github.com/muhdanfyan/api-risethub/internal/models"
)

type CourseHandler struct{}

func NewCourseHandler() *CourseHandler {
	return &CourseHandler{}
}

func (h *CourseHandler) List(c *gin.Context) {
	var courses []models.Course

	query := database.DB.Model(&models.Course{})

	// Filter by category
	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}

	// Filter by level
	if level := c.Query("level"); level != "" {
		query = query.Where("level = ?", level)
	}

	// Filter by free
	if isFree := c.Query("is_free"); isFree != "" {
		query = query.Where("is_free = ?", isFree == "true")
	}

	// Search
	if search := c.Query("search"); search != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch courses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"courses": courses})
}

func (h *CourseHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	var course models.Course
	if err := database.DB.Preload("Curriculum").Where("slug = ?", slug).First(&course).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"course": course})
}

func (h *CourseHandler) Highlighted(c *gin.Context) {
	var courses []models.Course

	if err := database.DB.Where("is_highlighted = ?", true).Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch highlighted courses"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"courses": courses})
}

func (h *CourseHandler) Enroll(c *gin.Context) {
	userID, _ := c.Get("user_id")
	courseID := c.Param("id")

	// Check if course exists
	var course models.Course
	if err := database.DB.First(&course, courseID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	// Check if already enrolled
	var existingEnrollment models.Enrollment
	if err := database.DB.Where("user_id = ? AND course_id = ?", userID, courseID).First(&existingEnrollment).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Already enrolled in this course"})
		return
	}

	enrollment := models.Enrollment{
		UserID:   userID.(uint),
		CourseID: course.ID,
	}

	if err := database.DB.Create(&enrollment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to enroll"})
		return
	}

	// Update total students
	database.DB.Model(&course).Update("total_students", course.TotalStudents+1)

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Enrolled successfully",
		"enrollment": enrollment,
	})
}

func (h *CourseHandler) MyCourses(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var enrollments []models.Enrollment
	if err := database.DB.Preload("Course").Where("user_id = ?", userID).Find(&enrollments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch enrollments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"enrollments": enrollments})
}
