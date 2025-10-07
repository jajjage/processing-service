package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel contains common fields for all models
type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"                   example:"1"`
	CreatedAt time.Time      `                                                      json:"created_at"           example:"2023-09-06T14:00:00Z"`
	UpdatedAt time.Time      `                                                      json:"updated_at"           example:"2023-09-06T14:00:00Z"`
	DeletedAt gorm.DeletedAt `                                                      json:"deleted_at,omitempty" example:"2023-09-06T14:00:00Z" swaggertype:"primitive,string"`
}
