package apputils

import (
	"time"

	"processing_service/infra/logger"

	"github.com/google/uuid"
)

// ProcessingMetrics tracks metrics for submission processing
type ProcessingMetrics struct {
	SubmissionID   uuid.UUID `json:"submission_id"`
	ProcessingTime float64   `json:"processing_time_seconds"`
	Status         string    `json:"status"`
	Error          string    `json:"error,omitempty"`
	StepsCompleted int       `json:"steps_completed"`
	TotalSteps     int       `json:"total_steps"`
}

// MetricsCollector collects and logs processing metrics
type MetricsCollector struct {
	metrics map[uuid.UUID]*ProcessingMetrics
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		metrics: make(map[uuid.UUID]*ProcessingMetrics),
	}
}

// StartProcessing records the start of processing for a submission
func (mc *MetricsCollector) StartProcessing(submissionID uuid.UUID) {
	mc.metrics[submissionID] = &ProcessingMetrics{
		SubmissionID: submissionID,
		TotalSteps:   3, // Save to DB, OCR processing, Manual entry processing
	}
}

// CompleteStep records completion of a processing step
func (mc *MetricsCollector) CompleteStep(submissionID uuid.UUID, stepName string) {
	if metrics, exists := mc.metrics[submissionID]; exists {
		metrics.StepsCompleted++
		logger.Infof("Submission %s: Completed step '%s' (%d/%d)",
			submissionID, stepName, metrics.StepsCompleted, metrics.TotalSteps)
	}
}

// FinishProcessing records the completion of all processing
func (mc *MetricsCollector) FinishProcessing(
	submissionID uuid.UUID,
	status string,
	processingTime time.Duration,
	err error,
) {
	if metrics, exists := mc.metrics[submissionID]; exists {
		metrics.ProcessingTime = processingTime.Seconds()
		metrics.Status = status

		if err != nil {
			metrics.Error = err.Error()
		}

		// Log the metrics
		logger.Infof("Submission %s processing finished - Status: %s, Time: %.2fs, Steps: %d/%d",
			submissionID, metrics.Status, metrics.ProcessingTime,
			metrics.StepsCompleted, metrics.TotalSteps)

		// Remove from metrics map
		delete(mc.metrics, submissionID)
	}
}

// GetProcessingMetrics returns the current metrics for a submission
func (mc *MetricsCollector) GetProcessingMetrics(submissionID uuid.UUID) *ProcessingMetrics {
	return mc.metrics[submissionID]
}
