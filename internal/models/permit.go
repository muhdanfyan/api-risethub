package models

import (
	"time"

	"gorm.io/gorm"
)

type ResearchPermit struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID         uint       `json:"user_id"`
	LocationID     uint       `json:"location_id"`
	Title          string     `gorm:"not null" json:"title"`
	Description    string     `gorm:"type:text" json:"description"`
	Status         string     `gorm:"default:pending" json:"status"` // pending, approved, rejected
	KTPURL         string     `json:"ktp_url"`
	ProposalURL    string     `json:"proposal_url"`
	CoverLetterURL string     `json:"cover_letter_url"`
	SubmittedAt    time.Time  `json:"submitted_at"`
	ReviewedAt     *time.Time `json:"reviewed_at"`
	ReviewerNotes  string     `json:"reviewer_notes"`

	User     User             `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Location ResearchLocation `gorm:"foreignKey:LocationID" json:"location,omitempty"`
}

type PermitCreateInput struct {
	LocationID     uint   `json:"location_id" binding:"required"`
	Title          string `json:"title" binding:"required"`
	Description    string `json:"description"`
	KTPURL         string `json:"ktp_url"`
	ProposalURL    string `json:"proposal_url"`
	CoverLetterURL string `json:"cover_letter_url"`
}

type PermitStatusInput struct {
	Status        string `json:"status" binding:"required,oneof=pending approved rejected"`
	ReviewerNotes string `json:"reviewer_notes"`
}
