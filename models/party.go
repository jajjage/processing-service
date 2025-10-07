package models

import (
	"github.com/google/uuid"
)

// Party represents the political party model (per election)
type Party struct {
	BaseModel
	ElectionID   uuid.UUID `json:"election_id"   gorm:"type:uuid;not null;references:elections(id)"`
	Name         string    `json:"name"          gorm:"type:varchar(100);not null"`
	Code         string    `json:"code"          gorm:"type:varchar(10);not null"` // "APC", "PDP", "LP"
	Color        *string   `json:"color"         gorm:"type:varchar(7)"`           // Hex color for visualizations
	LogoURL      *string   `json:"logo_url"      gorm:"type:varchar(500)"`
	IsActive     bool      `json:"is_active"     gorm:"default:true"`
	DisplayOrder int       `json:"display_order" gorm:"default:0"`
}
