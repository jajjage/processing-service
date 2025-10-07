package store_test

import (
	"context"
	"os"
	"testing"

	"processing_service/config"
	"processing_service/infra/database"
	"processing_service/models"
	"processing_service/store"
	"processing_service/tests/testutils"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubmissionStoreInterfaceImplementation(t *testing.T) {
	// This test ensures that SubmissionStore implements SubmissionStoreInterface
	var _ store.SubmissionStoreInterface = &store.SubmissionStore{}
}

func TestMockSubmissionStoreInterfaceImplementation(t *testing.T) {
	// This test ensures that MockSubmissionStore implements SubmissionStoreInterface
	var _ store.SubmissionStoreInterface = &testutils.MockSubmissionStore{}
}

// setupTestDB initializes a test database connection
func setupTestDB(t *testing.T) *store.SubmissionStore {
	// Check if we're running in CI or want to skip DB tests
	if os.Getenv("SKIP_DB_TESTS") == "true" {
		t.Skip("Skipping database tests")
	}

	// Use test database configuration
	dbConfig := config.DatabaseConfig{
		Host:     getEnvOrDefault("TEST_DB_HOST", "localhost"),
		Port:     getEnvOrDefault("TEST_DB_PORT", "5432"),
		User:     getEnvOrDefault("TEST_DB_USER", "user"),
		Password: getEnvOrDefault("TEST_DB_PASSWORD", "password"),
		DBName:   getEnvOrDefault("TEST_DB_NAME", "test_db"),
		SSLMode:  getEnvOrDefault("TEST_DB_SSL_MODE", "disable"),
	}

	// Initialize database connection
	db, err := database.InitDB(dbConfig)
	require.NoError(t, err, "Failed to connect to test database")

	// Create submission store
	return store.NewSubmissionStore(db)
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func TestSubmissionStore_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	// Setup
	store := setupTestDB(t)
	ctx := context.Background()

	// Test data
	submissionID := uuid.New()
	testSubmission := &models.Submission{
		ID:            submissionID,
		UserID:        uuid.New(),
		ElectionID:    uuid.New(),
		PollingUnitID: uuid.New(),
		ImageURL:      "http://example.com/test.jpg",
		ImageHash:     "testhash123",
		ImageSizeBytes: 1024,
		ImageWidth:    800,
		ImageHeight:   600,
		Status:        "processed",
	}

	// Test CreateValidatedSubmission
	t.Run("CreateValidatedSubmission", func(t *testing.T) {
		err := store.CreateValidatedSubmission(ctx, testSubmission)
		assert.NoError(t, err)
	})

	// Test GetSubmissionByID
	t.Run("GetSubmissionByID", func(t *testing.T) {
		submission, err := store.GetSubmissionByID(ctx, submissionID)
		assert.NoError(t, err)
		assert.Equal(t, testSubmission.ID, submission.ID)
		assert.Equal(t, testSubmission.ImageHash, submission.ImageHash)
	})

	// Test DeleteSubmission
	t.Run("DeleteSubmission", func(t *testing.T) {
		err := store.DeleteSubmission(ctx, submissionID)
		assert.NoError(t, err)

		// Verify deletion
		_, err = store.GetSubmissionByID(ctx, submissionID)
		assert.Error(t, err) // Should return error as submission is deleted
	})
}
