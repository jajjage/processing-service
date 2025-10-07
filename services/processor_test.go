package services_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	"processing_service/services"
	"processing_service/tests/testutils"

	"github.com/go-redis/redismock/v9"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// setupTestEnvironment sets up the test environment
func setupTestEnvironment(t *testing.T) func() {
	// Create uploads directory if it doesn't exist
	err := os.MkdirAll("../uploads", 0o755)
	if err != nil {
		t.Fatalf("Failed to create uploads directory: %v", err)
	}

	// Create temp directory if it doesn't exist
	err = os.MkdirAll("../tmp", 0o755)
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}

	// Return cleanup function
	return func() {
		// Cleanup can be added here if needed
	}
}

// createTestProcessorConfig creates a test configuration for the processor
func createTestProcessorConfig() services.ProcessorConfig {
	return services.ProcessorConfig{
		ConsumerGroup:       "processing_workers",
		ConsumerName:        "test-consumer", // Set consistent consumer name for testing
		ProcessingTimeout:   30 * time.Second,
		MaxMemoryPerWorker:  50 << 20, // 50MB
		PermanentStorageDir: "../uploads",
		BatchSize:           10,
		PollInterval:        100 * time.Millisecond,
		Workers:             2,
	}
}

func TestProcessor_ProcessTask_Success(t *testing.T) {
	cleanup := setupTestEnvironment(t)
	defer cleanup()

	// Create a channel to signal when the task is processed
	taskProcessed := make(chan struct{})

	mockStore := new(testutils.MockSubmissionStore)
	config := createTestProcessorConfig()

	// Create Redis mock
	redisClient, redisMock := redismock.NewClientMock()
	redisMock.MatchExpectationsInOrder(false)

	// Create test data
	submissionID := uuid.New()
	userID := uuid.New()
	electionID := uuid.New()
	pollingUnitID := uuid.New()

	// Create a simple test image
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}

	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	assert.NoError(t, err)

	fileData := buf.Bytes()

	// Create processing task
	task := services.ProcessingTask{
		SubmissionID: submissionID,
		FileData:     fileData,
		Priority:     1,
		EnqueuedAt:   time.Now(),
		Metadata: map[string]interface{}{
			"user_id":         userID.String(),
			"election_id":     electionID.String(),
			"polling_unit_id": pollingUnitID.String(),
		},
	}

	taskJSON, err := json.Marshal(task)
	assert.NoError(t, err)

	// Create the processor first, which will trigger group creation
	processor := services.NewProcessorWithRedis(mockStore, config, redisClient)

	// Mock error response indicating group already exists
	redisMock.ExpectXGroupCreateMkStream("submission_tasks", "processing_workers", "$").
		SetErr(fmt.Errorf("BUSYGROUP Consumer Group name already exists"))

	// Mock initial empty reads for both workers
	for i := 0; i < 10; i++ {
		redisMock.ExpectXReadGroup(&redis.XReadGroupArgs{
			Group:    "processing_workers",
			Consumer: fmt.Sprintf("test-consumer-%d", i%2),
			Streams:  []string{"submission_tasks", ">"},
			Count:    int64(config.BatchSize),
			Block:    500 * time.Millisecond,
		}).SetVal([]redis.XStream{})
	}

	// Then add our actual task expectation
	redisMock.ExpectXReadGroup(&redis.XReadGroupArgs{
		Group:    "processing_workers",
		Consumer: "test-consumer-0",
		Streams:  []string{"submission_tasks", ">"},
		Count:    int64(config.BatchSize),
		Block:    500 * time.Millisecond,
	}).SetVal([]redis.XStream{
		{
			Stream: "submission_tasks",
			Messages: []redis.XMessage{
				{
					ID: "test-message-id",
					Values: map[string]interface{}{
						"task": string(taskJSON),
					},
				},
			},
		},
	})

	// Mock store expectations - these should be called exactly once
	mockStore.On("IsDuplicateHash", mock.Anything, mock.Anything).Once().Return(false, nil)
	mockStore.On("CreateValidatedSubmission", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		// Signal that the task has been processed
		close(taskProcessed)
	}).Once().Return(nil)

	// Mock Redis ack with a pattern matcher for the message ID
	redisMock.ExpectXAck("submission_tasks", "processing_workers", "test-message-id").SetVal(1)

	// Start processor
	go processor.Start()

	// Wait for task to be processed with a timeout
	select {
	case <-taskProcessed:
		// Task was processed successfully
	case <-time.After(5 * time.Second):
		t.Fatal("Test timed out waiting for task to be processed")
	}

	// Stop processor
	processor.Stop()

	// Wait for cleanup
	time.Sleep(100 * time.Millisecond)

	// Assert expectations
	mockStore.AssertExpectations(t)

	if err := redisMock.ExpectationsWereMet(); err != nil {
		t.Errorf("Redis mock expectations were not met: %v", err)
	}
}
