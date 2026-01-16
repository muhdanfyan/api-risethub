package models

import (
	"time"

	"gorm.io/gorm"
)

type Testimonial struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID     uint   `json:"user_id"`
	Content    string `gorm:"type:text;not null" json:"content"`
	Rating     int    `gorm:"default:5" json:"rating"`
	IsFeatured bool   `gorm:"default:false" json:"is_featured"`

	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type TestimonialInput struct {
	Content string `json:"content" binding:"required"`
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
}
