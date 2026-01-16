package models

import (
	"time"

	"gorm.io/gorm"
)

type ResearchLocation struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name         string `gorm:"not null" json:"name"`
	Category     string `json:"category"`
	Description  string `gorm:"type:text" json:"description"`
	Address      string `json:"address"`
	City         string `json:"city"`
	Province     string `json:"province"`
	ContactEmail string `json:"contact_email"`
	ContactPhone string `json:"contact_phone"`
	WebsiteURL   string `json:"website_url"`
	ImageURL     string `json:"image_url"`
	Requirements string `gorm:"type:text" json:"requirements"`
}
