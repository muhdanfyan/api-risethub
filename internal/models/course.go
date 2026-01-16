package models

import (
	"time"

	"gorm.io/gorm"
)

type Course struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Title         string  `gorm:"type:varchar(255);not null" json:"title"`
	Slug          string  `gorm:"type:varchar(255);uniqueIndex;not null" json:"slug"`
	Description   string  `gorm:"type:text" json:"description"`
	ThumbnailURL  string  `gorm:"type:varchar(500)" json:"thumbnail_url"`
	Price         float64 `gorm:"default:0" json:"price"`
	IsFree        bool    `gorm:"default:true" json:"is_free"`
	Category      string  `gorm:"type:varchar(100)" json:"category"`
	Level         string  `gorm:"type:varchar(50)" json:"level"` // beginner, intermediate, advanced
	Rating        float64 `gorm:"default:0" json:"rating"`
	TotalStudents int     `gorm:"default:0" json:"total_students"`
	DurationHours int     `json:"duration_hours"`
	IsHighlighted bool    `gorm:"default:false" json:"is_highlighted"`

	Curriculum []CourseCurriculum `gorm:"foreignKey:CourseID" json:"curriculum,omitempty"`
}

type CourseCurriculum struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	CourseID        uint   `json:"course_id"`
	Title           string `gorm:"not null" json:"title"`
	Description     string `json:"description"`
	VideoURL        string `json:"video_url"`
	DurationMinutes int    `json:"duration_minutes"`
	OrderIndex      int    `json:"order_index"`
	IsFreePreview   bool   `gorm:"default:false" json:"is_free_preview"`
}

type Enrollment struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID      uint       `gorm:"uniqueIndex:idx_user_course" json:"user_id"`
	CourseID    uint       `gorm:"uniqueIndex:idx_user_course" json:"course_id"`
	Progress    float64    `gorm:"default:0" json:"progress"`
	CompletedAt *time.Time `json:"completed_at"`

	User   User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Course Course `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}
