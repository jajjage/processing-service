package store_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"processing_service/infra/logger"
	"processing_service/models"
	"processing_service/store"
	"processing_service/tests/testutils"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestMain(m *testing.M) {
	// Load test environment variables before running tests
	if err := godotenv.Load("../.env.test"); err != nil {
		logger.Warnf("Warning: .env.test file not found: %v", err)
	}
	os.Exit(m.Run())
}

func TestSubmissionStoreInterfaceImplementation(t *testing.T) {
	// This test ensures that SubmissionStore implements SubmissionStoreInterface
	var _ store.SubmissionStoreInterface = &store.SubmissionStore{}
}

func TestMockSubmissionStoreInterfaceImplementation(t *testing.T) {
	// This test ensures that MockSubmissionStore implements SubmissionStoreInterface
	var _ store.SubmissionStoreInterface = &testutils.MockSubmissionStore{}
}

// setupTestDB initializes a test database connection and sets up tables
func setupTestDB(t *testing.T) (*store.TestSubmissionStore, func()) {
	// Skip if running in short mode
	if testing.Short() {
		t.Skip("Skipping database test in short mode")
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		t.Fatal("DB_NAME environment variable not set")
	}

	// Build DSN from environment variables
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		dbName,
		os.Getenv("DB_PORT"),
	)

	// Connect to test database
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err, "Failed to connect to test database")

	sqlDB, err := db.DB()
	require.NoError(t, err, "Failed to get underlying *sql.DB")

	// Drop all tables to ensure a clean state
	err = db.Exec("DROP SCHEMA public CASCADE").Error
	require.NoError(t, err, "Failed to drop schema")
	err = db.Exec("CREATE SCHEMA public").Error
	require.NoError(t, err, "Failed to create schema")

	// Auto-migrate test tables with all required models
	err = db.AutoMigrate(
		&models.Submission{},
		&models.Election{},
		&models.PollingUnit{},
		&models.Party{},
		&models.Candidate{},
	)
	require.NoError(t, err, "Failed to migrate test tables")

	// Create test submission store
	submissionStore := store.NewTestSubmissionStore(db)

	// Return cleanup function
	cleanup := func() {
		// Drop all tables
		db.Exec("DROP SCHEMA public CASCADE")
		db.Exec("CREATE SCHEMA public")
		sqlDB.Close()
	}

	return submissionStore, cleanup
}

func TestSubmissionStore_Integration(t *testing.T) {
	// Setup
	submissionStore, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()

	// Test data
	now := time.Now().UTC()
	imageSize := 1024
	imageWidth := 800
	imageHeight := 600

	testSubmission := &models.Submission{
		BaseModel: models.BaseModel{
			ID:        uuid.New(),
			CreatedAt: now,
			UpdatedAt: now,
		},
		UserID:              uuid.New(),
		ElectionID:          uuid.New(),
		PollingUnitID:       uuid.New(),
		ImageURL:            "http://example.com/test.jpg",
		ImageHash:           "testhash123",
		ImageSizeBytes:      &imageSize,
		ImageWidth:          &imageWidth,
		ImageHeight:         &imageHeight,
		Status:              "processed",
		SubmissionTimestamp: now,
	}

	// Test CreateValidatedSubmission
	t.Run("CreateValidatedSubmission", func(t *testing.T) {
		err := submissionStore.CreateValidatedSubmission(ctx, testSubmission)
		assert.NoError(t, err)
	})

	// Test GetSubmissionByID
	t.Run("GetSubmissionByID", func(t *testing.T) {
		submission, err := submissionStore.GetSubmissionByID(ctx, testSubmission.ID)
		assert.NoError(t, err)
		assert.NotNil(t, submission)
		assert.Equal(t, testSubmission.ID, submission.ID)
		assert.Equal(t, testSubmission.ImageHash, submission.ImageHash)
		assert.Equal(t, testSubmission.ImageSizeBytes, submission.ImageSizeBytes)
		assert.Equal(t, testSubmission.ImageWidth, submission.ImageWidth)
		assert.Equal(t, testSubmission.ImageHeight, submission.ImageHeight)
	})

	// Test GetSubmissionByID with non-existent ID
	t.Run("GetSubmissionByID_NotFound", func(t *testing.T) {
		submission, err := submissionStore.GetSubmissionByID(ctx, uuid.New())
		assert.Error(t, err)
		assert.Nil(t, submission)
	})

	// Test DeleteSubmission
	t.Run("DeleteSubmission", func(t *testing.T) {
		err := submissionStore.DeleteSubmission(ctx, testSubmission.ID)
		assert.NoError(t, err)

		// Verify deletion
		_, err = submissionStore.GetSubmissionByID(ctx, testSubmission.ID)
		assert.Error(t, err)
	})
}
