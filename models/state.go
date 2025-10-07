package models

import (
	"github.com/google/uuid"
)

type State struct {
	BaseModel
	CountryID uuid.UUID `json:"country_id" gorm:"type:uuid;not null"`
	Name      string    `json:"name"       gorm:"type:varchar(100);not null"`
	Code      string    `json:"code"       gorm:"type:varchar(10);not null"`
}
