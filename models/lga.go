package models

import "github.com/google/uuid"

type Lga struct {
	BaseModel
	StateID      uuid.UUID `json:"state_id"      gorm:"type:uuid;not null"`
	Name         string    `json:"name"          gorm:"type:varchar(100);not null"`
	Code         string    `json:"code"          gorm:"type:varchar(3);unique;not null"`
	NationalCode string    `json:"national_code" gorm:"type:varchar(3);unique;not null"`
}

type LgaBulkPayload struct {
	StateID      uuid.UUID `json:"state_id"`
	Name         string    `json:"name"`
	Code         string    `json:"code"`
	NationalCode string    `json:"national_code"`
}
