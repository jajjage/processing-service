package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"processing_service/infra/database"
	"processing_service/infra/logger"
	"processing_service/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Errors
var (
	ErrSubmissionNotFound  = errors.New("submission not found")
	ErrDuplicateSubmission = errors.New("duplicate submission for polling unit")
)

// SubmissionStoreInterface defines the improved store contract
type SubmissionStoreInterface interface {
	// CreateValidatedSubmission creates a submission only after successful validation
	CreateValidatedSubmission(ctx context.Context, submission *models.Submission) error

	// GetSubmissionByID retrieves a submission
	GetSubmissionByID(ctx context.Context, id uuid.UUID) (*models.Submission, error)

	// DeleteSubmission removes a submission
	DeleteSubmission(ctx context.Context, id uuid.UUID) error

	// IsDuplicateHash checks for duplicate image hashes
	IsDuplicateHash(ctx context.Context, hash string) (bool, error)

	// CreatePendingSubmission creates a minimal record for tracking (optional)
	CreatePendingSubmission(ctx context.Context, submission *models.Submission) error
}

// SubmissionStore implements SubmissionStoreInterface
type SubmissionStore struct {
	db *gorm.DB
}

// NewSubmissionStore initializes with optimized pool settings
func NewSubmissionStore() SubmissionStoreInterface {
	db := database.GetDB()

	// tune DB pool
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
		sqlDB.SetConnMaxIdleTime(30 * time.Second)
	}

	return &SubmissionStore{db: db}
}

// CreateValidatedSubmission creates a complete submission record after validation
func (s *SubmissionStore) CreateValidatedSubmission(
	ctx context.Context,
	submission *models.Submission,
) error {
	logger.Debugf(
		"Creating validated submission for ID: %s with status: %s",
		submission.ID,
		submission.Status,
	)

	submission.CreatedAt = time.Now()
	submission.UpdatedAt = time.Now()

	// Create the complete submission record with all validated data
	err := s.db.WithContext(ctx).Create(submission).Error
	if err != nil {
		logger.Debugf("Failed to create validated submission: %v", err)
		// Map unique constraint errors to business error
		if strings.Contains(err.Error(), "duplicate key") ||
			strings.Contains(err.Error(), "unique constraint") {
			return ErrDuplicateSubmission
		}

		return err
	}

	logger.Debugf("Validated submission created successfully for ID: %s", submission.ID)

	return nil
}

// CreatePendingSubmission creates a minimal record for tracking purposes
// This is optional - only use if you need to track submissions before processing
func (s *SubmissionStore) CreatePendingSubmission(
	ctx context.Context,
	submission *models.Submission,
) error {
	logger.Debugf("Creating pending submission for ID: %s", submission.ID)

	// Create a minimal record with only essential fields
	minimalSubmission := &models.Submission{
		BaseModel:           models.BaseModel{ID: submission.ID},
		UserID:              submission.UserID,
		ElectionID:          submission.ElectionID,
		PollingUnitID:       submission.PollingUnitID,
		Status:              "pending",
		SubmissionTimestamp: submission.SubmissionTimestamp,
		Version:             1,
	}

	minimalSubmission.CreatedAt = time.Now()
	minimalSubmission.UpdatedAt = time.Now()

	err := s.db.WithContext(ctx).Create(minimalSubmission).Error
	if err != nil {
		logger.Debugf("Failed to create pending submission: %v", err)
		return err
	}

	logger.Debugf("Pending submission created successfully for ID: %s", submission.ID)

	return nil
}

// GetSubmissionByID fetches one submission by ID
func (s *SubmissionStore) GetSubmissionByID(
	ctx context.Context,
	id uuid.UUID,
) (*models.Submission, error) {
	logger.Debugf("Getting submission by ID: %s", id)

	var sub models.Submission
	if err := s.db.WithContext(ctx).First(&sub, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Debugf("Submission not found: %s", id)
			return nil, ErrSubmissionNotFound
		}

		logger.Debugf("Error getting submission: %v", err)

		return nil, err
	}

	logger.Debugf("Submission found: %s", id)

	return &sub, nil
}

// DeleteSubmission removes a submission (admin use)
func (s *SubmissionStore) DeleteSubmission(ctx context.Context, id uuid.UUID) error {
	res := s.db.WithContext(ctx).Delete(&models.Submission{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}

	if res.RowsAffected == 0 {
		return ErrSubmissionNotFound
	}

	return nil
}

// IsDuplicateHash checks if a submission with the given image hash already exists
func (s *SubmissionStore) IsDuplicateHash(ctx context.Context, hash string) (bool, error) {
	var count int64

	err := s.db.WithContext(ctx).
		Model(&models.Submission{}).
		Where("image_hash = ?", hash).
		Count(&count).
		Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
