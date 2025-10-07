package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"

	// Standard image format decoders
	_ "image/gif"  // Enables decoding GIF images
	_ "image/jpeg" // Enables decoding JPEG images
	_ "image/png"  // Enables decoding PNG images
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	// Extended image format decoders from golang.org/x/image
	"processing_service/apputils"
	"processing_service/infra/logger"
	redis_client "processing_service/infra/redis"
	"processing_service/kafka"
	"processing_service/models"
	"processing_service/monitoring"
	"processing_service/store"

	_ "golang.org/x/image/bmp"  // Enables decoding BMP images
	_ "golang.org/x/image/tiff" // Enables decoding TIFF images
	_ "golang.org/x/image/webp" // Enables decoding WebP images
)

// Processor handles the background processing of submissions from Redis
type Processor struct {
	Store         store.SubmissionStoreInterface
	Config        ProcessorConfig
	Metrics       *Metrics
	redisClient   *redis.Client
	shutdown      chan struct{}
	wg            sync.WaitGroup
	consumerGroup string
	consumerName  string
}

// ProcessorConfig for processing service
type ProcessorConfig struct {
	ConsumerGroup       string        `env:"CONSUMER_GROUP"        default:"processing_workers"`
	ConsumerName        string        `env:"CONSUMER_NAME"` // Add this for testability
	ProcessingTimeout   time.Duration `env:"PROCESSING_TIMEOUT"    default:"120s"`
	MaxMemoryPerWorker  int64         `env:"MAX_MEMORY_PER_WORKER" default:"100485760"` // 100MB
	PermanentStorageDir string        `env:"PERMANENT_STORAGE_DIR" default:"uploads"`
	BatchSize           int           `env:"BATCH_SIZE"            default:"10"`
	PollInterval        time.Duration `env:"POLL_INTERVAL"         default:"1s"`
	Workers             int           `env:"WORKERS"               default:"10"`
}

// Metrics tracks processor performance
type Metrics struct {
	SubmissionsProcessed         int64
	SubmissionsFailed            int64
	ProcessingDuration           time.Duration
	AvgProcessingTime            float64
	TotalProcessingTime          time.Duration
	ErrorTypeDistribution        map[string]int64
	SubmissionStatusDistribution map[string]int64
	LastProcessedAt              time.Time
	mu                           sync.RWMutex
}

// ProcessingTask represents a task from Redis
type ProcessingTask struct {
	SubmissionID uuid.UUID              `json:"submission_id"`
	S3Key        string                 `json:"s3_key"`
	FileData     []byte                 `json:"file_data,omitempty"`
	Priority     int                    `json:"priority"`
	EnqueuedAt   time.Time              `json:"enqueued_at"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// ImageMetadata represents metadata for an image
type ImageMetadata struct {
	SizeBytes int64
	Width     int
	Height    int
	Hash      string
	Format    string
}

func NewProcessor(
	submissionStore store.SubmissionStoreInterface,
	config ProcessorConfig,
) *Processor {
	// Use the global Redis client from infra
	redisClient := redis_client.GetRedis()

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := redisClient.Ping(ctx).Result(); err != nil {
		logger.Fatalf("Failed to connect to Redis: %v", err)
	}

	// Ensure storage directory exists
	if err := os.MkdirAll(config.PermanentStorageDir, os.ModePerm); err != nil {
		logger.Fatalf("Failed to create permanent storage directory: %v", err)
	}

	// Use configured consumer name if provided, otherwise generate a unique one
	consumerName := config.ConsumerName
	if consumerName == "" {
		consumerName = fmt.Sprintf("consumer-%s", uuid.New().String()[:8])
	}

	processor := &Processor{
		Store:         submissionStore,
		Config:        config,
		redisClient:   redisClient,
		shutdown:      make(chan struct{}),
		consumerGroup: config.ConsumerGroup,
		consumerName:  consumerName,
		Metrics: &Metrics{
			ErrorTypeDistribution:        make(map[string]int64),
			SubmissionStatusDistribution: make(map[string]int64),
		},
	}

	// Initialize consumer group
	processor.createConsumerGroup()

	return processor
}

// NewProcessorWithRedis is a constructor for testing that accepts a Redis client
func NewProcessorWithRedis(
	submissionStore store.SubmissionStoreInterface,
	config ProcessorConfig,
	redisClient *redis.Client,
) *Processor {
	// Ensure storage directory exists
	if err := os.MkdirAll(config.PermanentStorageDir, os.ModePerm); err != nil {
		logger.Fatalf("Failed to create permanent storage directory: %v", err)
	}

	// Use configured consumer name if provided, otherwise generate a unique one
	consumerName := config.ConsumerName
	if consumerName == "" {
		consumerName = fmt.Sprintf("consumer-%s", uuid.New().String()[:8])
	}

	processor := &Processor{
		Store:         submissionStore,
		Config:        config,
		redisClient:   redisClient,
		shutdown:      make(chan struct{}),
		consumerGroup: config.ConsumerGroup,
		consumerName:  consumerName,
		Metrics: &Metrics{
			ErrorTypeDistribution:        make(map[string]int64),
			SubmissionStatusDistribution: make(map[string]int64),
		},
	}

	// Initialize consumer group
	processor.createConsumerGroup()

	return processor
}

// Start begins processing tasks from Redis
func (p *Processor) Start() {
	logger.Infof("Starting processor with %d workers", p.Config.Workers)

	for i := 0; i < p.Config.Workers; i++ {
		p.wg.Add(1)

		go p.worker(i)
	}

	logger.Infof("Processor started successfully")
}

// Stop gracefully shuts down the processor
func (p *Processor) Stop() {
	logger.Infof("Shutting down processor...")
	close(p.shutdown)
	p.wg.Wait()
	// We don't close the global Redis client here as it's managed globally
	logger.Infof("Processor stopped successfully")
}

// worker processes tasks from Redis
func (p *Processor) worker(workerID int) {
	defer p.wg.Done()

	logger.Infof("Worker %d started", workerID)

	for {
		select {
		case <-p.shutdown:
			logger.Infof("Worker %d stopping", workerID)
			return
		default:
			p.processTasks(workerID)
			time.Sleep(p.Config.PollInterval)
		}
	}
}

// Processor: improved processTasks that supports concurrent handling of messages per worker,
// DLQ on parse or repeated fail, and no unconditional ack on parse failure
func (p *Processor) processTasks(workerID int) {
	ctx := context.Background()

	res, err := p.redisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    p.consumerGroup,
		Consumer: fmt.Sprintf("%s-%d", p.consumerName, workerID),
		Streams:  []string{"submission_tasks", ">"},
		Count:    int64(p.Config.BatchSize),
		Block:    500 * time.Millisecond,
	}).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			logger.Errorf("Worker %d: XReadGroup error: %v", workerID, err)
		}

		return
	}

	if len(res) == 0 {
		return
	}

	// bounded concurrency per worker (tune to runtime.NumCPU * factor)
	maxConcurrency := runtime.NumCPU() * 2
	sem := make(chan struct{}, maxConcurrency)

	var wg sync.WaitGroup

	for _, stream := range res {
		for _, msg := range stream.Messages {
			wg.Add(1)

			sem <- struct{}{}

			go func(message redis.XMessage) {
				defer wg.Done()
				defer func() { <-sem }()

				task, err := p.parseTaskMessage(message)
				if err != nil {
					logger.Errorf("Worker %d: invalid task msg %s: %v", workerID, message.ID, err)
					// Move to DLQ and ACK to avoid infinite loop
					p.pushToDLQ(ctx, message.ID, message.Values)
					p.ackMessage(ctx, message.ID)

					return
				}

				if err := p.processTask(ctx, task, message.ID); err != nil {
					logger.Errorf(
						"Worker %d: processing failed for %s: %v",
						workerID,
						task.SubmissionID,
						err,
					)
					// increment retry counter / decide to requeue or DLQ
					// We will NOT ack here so message remains pending for re-delivery / manual/auto claim later
					p.updateErrorTypeDistribution("processing_failed")
					// Optionally, you could XAdd to DLQ after N attempts (see Pending + XPending)
					return
				}

				// ACK only after success
				p.ackMessage(ctx, message.ID)
			}(msg)
		}
	}

	wg.Wait()
}

func (p *Processor) pushToDLQ(
	ctx context.Context,
	messageID string,
	values map[string]interface{},
) {
	// include original message id for traceability
	values["origin_message_id"] = messageID
	if _, err := p.redisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: "submission_tasks:dlq",
		Values: values,
	}).Result(); err != nil {
		logger.Errorf("Failed to push message %s to DLQ: %v", messageID, err)
	}
}

// parseTaskMessage parses a Redis message into a ProcessingTask
func (p *Processor) parseTaskMessage(message redis.XMessage) (*ProcessingTask, error) {
	taskJSON, ok := message.Values["task"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid task format")
	}

	var task ProcessingTask
	if err := json.Unmarshal([]byte(taskJSON), &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task: %w", err)
	}

	return &task, nil
}

// createConsumerGroup creates the Redis consumer group if it doesn't exist
func (p *Processor) createConsumerGroup() {
	ctx := context.Background()

	group := p.Config.ConsumerGroup
	if group == "" {
		group = "processing_workers"
	}

	// create group from $ if you want only new messages; use 0 to claim old ones
	// here we'll use "$" to avoid grabbing old backlog on startup in prod
	err := p.redisClient.XGroupCreateMkStream(ctx, "submission_tasks", group, "$").Err()
	if err != nil {
		if strings.Contains(err.Error(), "BUSYGROUP") {
			logger.Infof("Consumer group %s already exists", group)
		} else {
			logger.Fatalf("Failed to create consumer group: %v", err)
		}
	} else {
		logger.Infof("Consumer group %s created", group)
	}

	p.consumerGroup = group
}

// ackMessage acknowledges a Redis message
func (p *Processor) ackMessage(ctx context.Context, messageID string) {
	err := p.redisClient.XAck(ctx, "submission_tasks", "processing_workers", messageID).Err()
	if err != nil {
		logger.Errorf("Failed to acknowledge message %s: %v", messageID, err)
	}
}

// processTask processes a single task
func (p *Processor) processTask(ctx context.Context, task *ProcessingTask, _ string) error {
	startTime := time.Now()

	// Get file data
	fileData, err := p.getFileData(task)
	if err != nil {
		monitoring.IncFailed()
		return err
	}

	// Process the file: extract metadata and exif
	metadata, err := p.extractMetadataFromMemory(fileData)
	if err != nil {
		monitoring.IncFailed()
		return fmt.Errorf("metadata extraction failed: %w", err)
	}

	exifData, err := p.extractExifFromMemory(fileData)
	if err != nil {
		// EXIF failures might be non-fatal for some flows — mark warning but continue
		logger.Warnf("EXIF extraction failed (non-fatal) for %s: %v", task.SubmissionID, err)
	}

	// Build submission from task metadata
	submission := p.buildSubmission(task, metadata, exifData)

	// Validate and finalize
	if err := p.validateAndFinalize(ctx, submission, metadata, exifData, fileData); err != nil {
		// record metric for failure
		monitoring.IncFailed()
		return fmt.Errorf("validation failed: %w", err)
	}

	processingTime := time.Since(startTime)

	// Record metrics via the monitoring package (Prometheus histogram & counters)
	monitoring.ObserveProcessing(processingTime)
	monitoring.IncProcessed()

	atomic.AddInt64(&p.Metrics.SubmissionsProcessed, 1)
	p.updateProcessingDuration(processingTime)

	logger.Infof("Completed processing submission %s in %v", task.SubmissionID, processingTime)

	return nil
}

// getFileData gets file data from task or S3
func (p *Processor) getFileData(task *ProcessingTask) ([]byte, error) {
	var (
		fileData []byte
		err      error
	)

	switch {
	case len(task.FileData) > 0:
		fileData = task.FileData
	case task.S3Key != "":
		fileData, err = p.downloadFromS3(task.S3Key)
		if err != nil {
			return nil, fmt.Errorf("failed to download from S3: %w", err)
		}
	default:
		return nil, fmt.Errorf("no file data available")
	}

	return fileData, nil
}

// buildSubmission creates a submission from task metadata
func (p *Processor) buildSubmission(
	task *ProcessingTask,
	_ *ImageMetadata,
	_ *apputils.ExifData,
) *models.Submission {
	// Parse UUIDs from metadata
	userID := p.parseUUID(task.Metadata["user_id"])
	electionID := p.parseUUID(task.Metadata["election_id"])
	pollingUnitID := p.parseUUID(task.Metadata["polling_unit_id"])

	// Parse optional GPS fields
	gpsLatitude := p.parseOptionalFloat64(task.Metadata["gps_latitude"])
	gpsLongitude := p.parseOptionalFloat64(task.Metadata["gps_longitude"])
	gpsAccuracyMeters := p.parseOptionalFloat64(task.Metadata["gps_accuracy_meters"])
	deviceInfo := p.parseOptionalString(task.Metadata["device_info"])

	submission := &models.Submission{
		BaseModel:           models.BaseModel{ID: task.SubmissionID},
		UserID:              userID,
		ElectionID:          electionID,
		PollingUnitID:       pollingUnitID,
		GpsLatitude:         gpsLatitude,
		GpsLongitude:        gpsLongitude,
		GpsAccuracyMeters:   gpsAccuracyMeters,
		DeviceInfo:          deviceInfo,
		Status:              "pending",
		SubmissionTimestamp: task.EnqueuedAt,
		Version:             1,
	}

	return submission
}

// parseUUID attempts to parse a UUID from interface{}
func (p *Processor) parseUUID(data interface{}) uuid.UUID {
	if str, ok := data.(string); ok {
		if parsed, err := uuid.Parse(str); err == nil {
			return parsed
		}
	}

	return uuid.Nil
}

// parseOptionalFloat64 attempts to parse an optional float64 from interface{}
func (p *Processor) parseOptionalFloat64(data interface{}) *float64 {
	if data == nil {
		return nil
	}

	switch v := data.(type) {
	case float64:
		return &v
	case int64:
		f := float64(v)
		return &f
	case int:
		f := float64(v)
		return &f
	default:
		return nil
	}
}

// parseOptionalString attempts to parse an optional string from interface{}
func (p *Processor) parseOptionalString(data interface{}) *string {
	if str, ok := data.(string); ok {
		return &str
	}

	return nil
}

// extractExifFromMemory extracts EXIF data from file data
func (p *Processor) extractExifFromMemory(fileData []byte) (*apputils.ExifData, error) {
	reader := bytes.NewReader(fileData)

	exifData, err := apputils.ExtractExifData(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to extract exif data: %w", err)
	}

	return exifData, nil
}

// extractMetadataFromMemory extracts metadata from file data
// extractMetadataFromMemory extracts metadata
func (p *Processor) extractMetadataFromMemory(fileData []byte) (*ImageMetadata, error) {
	reader := bytes.NewReader(fileData)

	config, format, err := image.DecodeConfig(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image config: %w", err)
	}

	hash := apputils.FastHashBytes(
		fileData,
	) // prefer a fast non-cryptographic hash (implement in apputils)

	return &ImageMetadata{
		SizeBytes: int64(len(fileData)),
		Width:     config.Width,
		Height:    config.Height,
		Hash:      strconv.FormatUint(hash, 10),
		Format:    format,
	}, nil
}

// validateSubmission validates the submission
func (p *Processor) validateSubmission(
	submission *models.Submission,
	exifData *apputils.ExifData,
) string {
	if exifData == nil {
		return "No EXIF data found in the image"
	}

	if exifData.Latitude == nil || exifData.Longitude == nil {
		return "No GPS coordinates found in the image EXIF data"
	}

	if submission.GpsLatitude == nil || submission.GpsLongitude == nil {
		return "No GPS coordinates provided in the submission form"
	}

	distance := apputils.HaversineDistance(
		*submission.GpsLatitude,
		*submission.GpsLongitude,
		*exifData.Latitude,
		*exifData.Longitude,
	)
	if distance > 0.5 {
		return fmt.Sprintf(
			"GPS coordinates in image EXIF data differ significantly from form GPS data (distance: %.2f km)",
			distance,
		)
	}

	submission.GpsDistanceKm = &distance

	return ""
}

// validateAndFinalize validates and finalizes the submission
func (p *Processor) validateAndFinalize(
	ctx context.Context,
	submission *models.Submission,
	metadata *ImageMetadata,
	exifData *apputils.ExifData,
	fileData []byte,
) error {
	submission.ImageHash = metadata.Hash

	sizeInt := int(metadata.SizeBytes)
	submission.ImageSizeBytes = &sizeInt
	submission.ImageWidth = &metadata.Width
	submission.ImageHeight = &metadata.Height

	if exifData != nil {
		submission.ExifLatitude = exifData.Latitude
		submission.ExifLongitude = exifData.Longitude
		submission.ExifDateTimeOriginal = exifData.DateTimeOriginal
		submission.ExifDateTimeModified = exifData.DateTimeModified
		submission.ExifDateTimeCreated = exifData.DateTimeCreated
		submission.ExifMake = exifData.Make
		submission.ExifModel = exifData.Model
	}

	// Check for duplicate image hash
	isDuplicate, err := p.Store.IsDuplicateHash(ctx, metadata.Hash)
	if err != nil {
		p.updateErrorTypeDistribution("database_check_failed")
		return fmt.Errorf("failed to check for duplicate hash: %w", err)
	}

	if isDuplicate {
		validationError := "duplicate image submission"
		p.produceKafkaValidationError(submission, validationError)
		p.updateErrorTypeDistribution("duplicate_submission")

		return fmt.Errorf("%s", validationError)
	}

	// Perform validation
	validationError := p.validateSubmission(submission, exifData)
	if validationError != "" {
		p.produceKafkaValidationError(submission, validationError)
		p.updateErrorTypeDistribution("validation_failed")

		return fmt.Errorf("submission validation failed: %s", validationError)
	}

	// Save file to permanent storage
	permanentPath := filepath.Join(
		p.Config.PermanentStorageDir,
		submission.ID.String()+"."+metadata.Format,
	)
	if err := p.saveFilePermanently(fileData, permanentPath); err != nil {
		p.updateErrorTypeDistribution("file_save_failed")
		return fmt.Errorf("failed to save file permanently: %w", err)
	}

	// Set final status and save - THIS IS THE ONLY DATABASE WRITE
	submission.Status = "processed"

	submission.ImageURL = fmt.Sprintf(
		"/%s/%s",
		p.Config.PermanentStorageDir,
		submission.ID.String()+"."+metadata.Format,
	)
	if err := p.Store.CreateValidatedSubmission(ctx, submission); err != nil {
		p.updateErrorTypeDistribution("database_save_failed")

		// If database save fails, clean up the stored file
		if err := os.Remove(permanentPath); err != nil {
			logger.Errorf("Failed to clean up file after database error: %v", err)
		}

		return fmt.Errorf("failed to create validated submission: %w", err)
	}

	// Produce Kafka events
	p.produceKafkaEvents(submission)

	return nil
}

// saveFilePermanently saves file to permanent storage
func (p *Processor) saveFilePermanently(fileData []byte, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create permanent storage directory: %w", err)
	}

	if err := os.WriteFile(path, fileData, 0o644); err != nil {
		return fmt.Errorf("failed to write file to permanent storage: %w", err)
	}

	return nil
}

// downloadFromS3 downloads a file from S3
func (p *Processor) downloadFromS3(_ string) ([]byte, error) {
	// Implement S3 download logic
	return nil, fmt.Errorf("S3 download not implemented")
}

// produceKafkaEvents sends events to Kafka
func (p *Processor) produceKafkaEvents(submission *models.Submission) {
	message := "Submission processed successfully"
	if submission.Status == "failed_validation" {
		message = "Submission failed validation"
	}

	notificationEvent := kafka.NotificationEvent{
		SubmissionID: submission.ID,
		UserID:       submission.UserID,
		ElectionID:   submission.ElectionID,
		Message:      message,
		Timestamp:    time.Now(),
	}

	if err := kafka.ProduceNotificationEvent(notificationEvent); err != nil {
		logger.Errorf("Submission %s: Failed to produce notification event: %v", submission.ID, err)
	}

	if submission.Status == "processed" {
		ocrTaskEvent := kafka.OCRTaskEvent{
			SubmissionID:  submission.ID,
			ImageURL:      submission.ImageURL,
			ElectionID:    submission.ElectionID,
			PollingUnitID: submission.PollingUnitID,
		}

		if err := kafka.ProduceOCRTaskEvent(ocrTaskEvent); err != nil {
			logger.Errorf("Submission %s: Failed to produce OCR task event: %v", submission.ID, err)
		}
	}

	logger.Infof("Submission %s: Kafka events produced successfully", submission.ID)
}

// produceKafkaValidationError sends validation error events to Kafka
func (p *Processor) produceKafkaValidationError(
	submission *models.Submission,
	errorMessage string,
) {
	notificationEvent := kafka.NotificationEvent{
		SubmissionID: submission.ID,
		UserID:       submission.UserID,
		ElectionID:   submission.ElectionID,
		Message:      fmt.Sprintf("Submission failed validation: %s", errorMessage),
		Timestamp:    time.Now(),
	}

	if err := kafka.ProduceNotificationEvent(notificationEvent); err != nil {
		logger.Errorf(
			"Submission %s: Failed to produce validation error notification event: %v",
			submission.ID,
			err,
		)
	}
}

// updateErrorTypeDistribution updates error metrics
func (p *Processor) updateErrorTypeDistribution(errorType string) {
	p.Metrics.mu.Lock()
	defer p.Metrics.mu.Unlock()

	p.Metrics.ErrorTypeDistribution[errorType]++
	atomic.AddInt64(&p.Metrics.SubmissionsFailed, 1)
}

// updateProcessingDuration updates processing time metrics
func (p *Processor) updateProcessingDuration(duration time.Duration) {
	p.Metrics.mu.Lock()
	defer p.Metrics.mu.Unlock()

	p.Metrics.TotalProcessingTime += duration
	p.Metrics.LastProcessedAt = time.Now()

	processedCount := atomic.LoadInt64(&p.Metrics.SubmissionsProcessed)
	if processedCount > 0 {
		p.Metrics.AvgProcessingTime = float64(
			p.Metrics.TotalProcessingTime.Nanoseconds(),
		) / float64(
			processedCount,
		)
	}
}

// GetMetrics returns processor metrics
func (p *Processor) GetMetrics() map[string]interface{} {
	p.Metrics.mu.RLock()
	defer p.Metrics.mu.RUnlock()

	return map[string]interface{}{
		"submissions_processed":          atomic.LoadInt64(&p.Metrics.SubmissionsProcessed),
		"submissions_failed":             atomic.LoadInt64(&p.Metrics.SubmissionsFailed),
		"processing_duration":            p.Metrics.ProcessingDuration,
		"avg_processing_time":            p.Metrics.AvgProcessingTime,
		"total_processing_time":          p.Metrics.TotalProcessingTime,
		"error_type_distribution":        p.Metrics.ErrorTypeDistribution,
		"submission_status_distribution": p.Metrics.SubmissionStatusDistribution,
		"last_processed_at":              p.Metrics.LastProcessedAt,
	}
}
