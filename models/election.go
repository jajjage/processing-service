package models

import (
	"time"

	"github.com/google/uuid"
)

// Election represents the election model
type Election struct {
	BaseModel
	Name                 string     `json:"name"                  gorm:"type:varchar(200);not null"`
	ElectionType         string     `json:"election_type"         gorm:"type:varchar(50);not null"` // presidential, gubernatorial, legislative
	CountryID            uuid.UUID  `json:"country_id"            gorm:"type:uuid;not null;references:countries(id)"`
	ElectionDate         time.Time  `json:"election_date"         gorm:"not null"`
	RegistrationDeadline *time.Time `json:"registration_deadline"`
	IsActive             bool       `json:"is_active"             gorm:"default:false"`
	Status               string     `json:"status"                gorm:"type:varchar(20);default:'upcoming'"` // upcoming, ongoing, completed, cancelled
}
