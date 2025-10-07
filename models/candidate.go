package models

import (
	"github.com/google/uuid"
)

// Candidate represents the candidate model
type Candidate struct {
	BaseModel
	ElectionID        uuid.UUID `json:"election_id"         gorm:"type:uuid;not null;references:elections(id)"`
	PartyID           uuid.UUID `json:"party_id"            gorm:"type:uuid;not null;references:parties(id)"`
	Position          string    `json:"position"            gorm:"type:varchar(50);not null"` // president, governor, senator
	CandidateName     string    `json:"candidate_name"      gorm:"type:varchar(200);not null"`
	RunningMate       *string   `json:"running_mate"        gorm:"type:varchar(200)"` // for president/governor
	CandidatePhotoURL *string   `json:"candidate_photo_url" gorm:"type:varchar(500)"`
	IsActive          bool      `json:"is_active"           gorm:"default:true"`
}
