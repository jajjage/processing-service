package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Submission represents the submission model
type Submission struct {
	BaseModel
	UserID               uuid.UUID                 `json:"user_id"                 gorm:"type:uuid;not null"`
	ElectionID           uuid.UUID                 `json:"election_id"             gorm:"type:uuid;not null"`
	PollingUnitID        uuid.UUID                 `json:"polling_unit_id"         gorm:"type:uuid;not null"`
	ImageURL             string                    `json:"image_url"               gorm:"type:varchar(500);not null"`
	ImageHash            string                    `json:"image_hash"              gorm:"type:varchar(64);not null"`
	ImageSizeBytes       *int                      `json:"image_size_bytes"        gorm:"type:integer"`
	ImageWidth           *int                      `json:"image_width"             gorm:"type:integer"`
	ImageHeight          *int                      `json:"image_height"            gorm:"type:integer"`
	GpsLatitude          *float64                  `json:"gps_latitude"            gorm:"type:decimal(10,8)"`
	GpsLongitude         *float64                  `json:"gps_longitude"           gorm:"type:decimal(11,8)"`
	GpsAccuracyMeters    *float64                  `json:"gps_accuracy_meters"     gorm:"type:decimal(8,2)"`
	GpsDistanceKm        *float64                  `json:"gps_distance_km"         gorm:"type:decimal(8,3)"` // Distance between form GPS and EXIF GPS
	ExifLatitude         *float64                  `json:"exif_latitude"           gorm:"type:decimal(10,8)"`
	ExifLongitude        *float64                  `json:"exif_longitude"          gorm:"type:decimal(11,8)"`
	ExifDateTimeOriginal *time.Time                `json:"exif_date_time_original" gorm:"type:timestamp"`
	ExifDateTimeModified *time.Time                `json:"exif_date_time_modified" gorm:"type:timestamp"`
	ExifDateTimeCreated  *time.Time                `json:"exif_date_time_created"  gorm:"type:timestamp"`
	ExifMake             *string                   `json:"exif_make"               gorm:"type:varchar(100)"`
	ExifModel            *string                   `json:"exif_model"              gorm:"type:varchar(100)"`
	DeviceInfo           *string                   `json:"device_info"             gorm:"type:jsonb"`
	ManualEntry          *string                   `json:"manual_entry"            gorm:"type:jsonb"`
	Status               string                    `json:"status"                  gorm:"type:varchar(20);default:'pending'"`
	SubmissionTimestamp  time.Time                 `json:"submission_timestamp"    gorm:"not null"`
	Version              int                       `json:"version"                 gorm:"default:1"`
	StatusHistory        []SubmissionStatusHistory `json:"status_history"          gorm:"foreignKey:SubmissionID"`
}

type SubmissionStatusHistory struct {
	ID           uuid.UUID `json:"id"            gorm:"type:uuid;primary_key"`
	SubmissionID uuid.UUID `json:"submission_id" gorm:"type:uuid;not null;index"`
	OldStatus    string    `json:"old_status"    gorm:"type:varchar(50);not null"`
	NewStatus    string    `json:"new_status"    gorm:"type:varchar(50);not null"`
	Reason       string    `json:"reason"        gorm:"type:text"`
	Timestamp    time.Time `json:"timestamp"     gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	// DeletedAt    gorm.DeletedAt `json:"deleted_at" gorm:"index"` // Exclude from Swagger docs
}

func (ssh *SubmissionStatusHistory) BeforeCreate(tx *gorm.DB) error {
	ssh.ID = uuid.New()
	return nil
}

// OCRResult represents the OCR result model
type OCRResult struct {
	BaseModel
	SubmissionID          uuid.UUID `json:"submission_id"           gorm:"type:uuid;not null"`
	Provider              string    `json:"provider"                gorm:"type:varchar(50);not null"`
	RawText               *string   `json:"raw_text"                gorm:"type:text"`
	StructuredData        *string   `json:"structured_data"         gorm:"type:jsonb"`
	ConfidenceScore       *float64  `json:"confidence_score"        gorm:"type:decimal(3,2)"`
	ProcessingTimeSeconds *float64  `json:"processing_time_seconds" gorm:"type:decimal(6,3)"`
	ProviderMetadata      *string   `json:"provider_metadata"       gorm:"type:jsonb"`
	Status                string    `json:"status"                  gorm:"type:varchar(20);default:'completed'"`
	ProcessedAt           time.Time `json:"processed_at"            gorm:"default:now()"`
}

// OCRConsensus represents the OCR consensus model
type OCRConsensus struct {
	BaseModel
	SubmissionID           uuid.UUID `json:"submission_id"            gorm:"type:uuid;not null;unique"`
	ConsensusData          string    `json:"consensus_data"           gorm:"type:jsonb;not null"`
	OverallConfidence      float64   `json:"overall_confidence"       gorm:"type:decimal(3,2);not null"`
	NeedsHumanVerification bool      `json:"needs_human_verification" gorm:"type:boolean;default:false"`
	ConsensusAlgorithm     string    `json:"consensus_algorithm"      gorm:"type:varchar(50);default:'weighted_average'"`
	ProviderAgreementLevel *float64  `json:"provider_agreement_level" gorm:"type:decimal(3,2)"`
}

// PollingUnitResult represents the polling unit result model
type PollingUnitResult struct {
	BaseModel
	ElectionID             uuid.UUID `json:"election_id"             gorm:"type:uuid;not null"`
	PollingUnitID          uuid.UUID `json:"polling_unit_id"         gorm:"type:uuid;not null"`
	SubmissionID           uuid.UUID `json:"submission_id"           gorm:"type:uuid;not null"`
	PartyVotes             string    `json:"party_votes"             gorm:"type:jsonb;not null"`
	TotalValidVotes        int       `json:"total_valid_votes"       gorm:"type:integer;not null"`
	TotalInvalidVotes      int       `json:"total_invalid_votes"     gorm:"type:integer;default:0"`
	TotalVotesCast         int       `json:"total_votes_cast"        gorm:"type:integer;not null"`
	VerificationMethod     *string   `json:"verification_method"     gorm:"type:varchar(50)"`
	VerificationConfidence *float64  `json:"verification_confidence" gorm:"type:decimal(3,2)"`
	VerifierIDs            *string   `json:"verifier_ids"            gorm:"type:uuid[]"`
	ResultTimestamp        time.Time `json:"result_timestamp"        gorm:"not null"`
	VerifiedAt             time.Time `json:"verified_at"             gorm:"not null"`
	IsFinal                bool      `json:"is_final"                gorm:"type:boolean;default:false"`
	IsDisputed             bool      `json:"is_disputed"             gorm:"type:boolean;default:false"`
	DisputeReason          *string   `json:"dispute_reason"          gorm:"type:text"`
}

// AggregatedResult represents the aggregated result model
type AggregatedResult struct {
	BaseModel
	ElectionID            uuid.UUID  `json:"election_id"             gorm:"type:uuid;not null"`
	AggregationLevel      string     `json:"aggregation_level"       gorm:"type:varchar(20);not null"`
	GeographicID          *uuid.UUID `json:"geographic_id"           gorm:"type:uuid"`
	GeographicName        string     `json:"geographic_name"         gorm:"type:varchar(200);not null"`
	PartyVotes            string     `json:"party_votes"             gorm:"type:jsonb;not null"`
	TotalValidVotes       int        `json:"total_valid_votes"       gorm:"type:integer;not null"`
	TotalInvalidVotes     int        `json:"total_invalid_votes"     gorm:"type:integer;default:0"`
	TotalVotesCast        int        `json:"total_votes_cast"        gorm:"type:integer;not null"`
	TotalPollingUnits     int        `json:"total_polling_units"     gorm:"type:integer;not null"`
	ReportingPollingUnits int        `json:"reporting_polling_units" gorm:"type:integer;not null"`
	ReportingPercentage   float64    `json:"reporting_percentage"    gorm:"type:decimal(5,2);not null"`
	LastUpdated           time.Time  `json:"last_updated"            gorm:"default:now()"`
}
