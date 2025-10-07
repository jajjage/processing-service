package models

import "github.com/google/uuid"

// Ward represents the ward model
type Ward struct {
	BaseModel
	LgaID uuid.UUID `json:"lga_id" gorm:"type:uuid;not null"`
	Name  string    `json:"name"   gorm:"type:varchar(100);not null"`
	Code  string    `json:"code"   gorm:"type:varchar(20);not null"`
}

type WardBulkPayload struct {
	LgaID uuid.UUID `json:"lga_id"`
	Name  string    `json:"name"`
	Code  string    `json:"code"`
}
