package models

import "github.com/google/uuid"

// PollingUnit represents the polling unit model
type PollingUnit struct {
	BaseModel
	WardID    uuid.UUID `json:"ward_id"   gorm:"type:uuid;not null"`
	Name      string    `json:"name"      gorm:"type:varchar(255);not null"`
	Code      string    `json:"code"      gorm:"type:varchar(50);unique;not null"`
	Latitude  float64   `json:"latitude"  gorm:"type:decimal(10,8)"`
	Longitude float64   `json:"longitude" gorm:"type:decimal(11,8)"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
}

type PollingUnitBulkPayload struct {
	WardID    uuid.UUID `json:"ward_id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	IsActive  bool      `json:"is_active"`
}
