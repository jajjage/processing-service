package kafka_test

import (
	"testing"
	"time"

	"processing_service/kafka"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestProduceSubmissionEvent(t *testing.T) {
	// Create a test event
	event := kafka.SubmissionEvent{
		ID:                  uuid.New(),
		UserID:              uuid.New(),
		ElectionID:          uuid.New(),
		PollingUnitID:       uuid.New(),
		ImageURL:            "http://example.com/image.jpg",
		ImageHash:           "abc123",
		Status:              "processed",
		SubmissionTimestamp: time.Now(),
		CreatedAt:           time.Now(),
	}

	// Call the function
	err := kafka.ProduceSubmissionEvent(event)

	// Assertions
	assert.NoError(t, err)
}

func TestProduceOCRTaskEvent(t *testing.T) {
	// Create a test event
	event := kafka.OCRTaskEvent{
		SubmissionID:  uuid.New(),
		ImageURL:      "http://example.com/image.jpg",
		ElectionID:    uuid.New(),
		PollingUnitID: uuid.New(),
	}

	// Call the function
	err := kafka.ProduceOCRTaskEvent(event)

	// Assertions
	assert.NoError(t, err)
}

func TestProduceNotificationEvent(t *testing.T) {
	// Create a test event
	event := kafka.NotificationEvent{
		SubmissionID: uuid.New(),
		UserID:       uuid.New(),
		ElectionID:   uuid.New(),
		Message:      "Test notification",
		Timestamp:    time.Now(),
	}

	// Call the function
	err := kafka.ProduceNotificationEvent(event)

	// Assertions
	assert.NoError(t, err)
}
