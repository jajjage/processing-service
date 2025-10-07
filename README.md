# Election Monitoring System - Processing Service

This service is part of the Election Monitoring System, responsible for processing and validating image submissions from polling units. It handles image validation, duplicate detection, and metadata extraction in a scalable and reliable way.

## Architecture Overview

The Processing Service is designed as a distributed image processing system with the following key components:

### Core Components

1. **Redis Stream Processor**
   - Consumes tasks from Redis streams using consumer groups
   - Supports multiple workers for parallel processing
   - Handles batching and backpressure
   - Implements reliable message delivery with acknowledgments

2. **Image Processing Pipeline**
   - Validates image formats (JPEG, PNG, GIF, BMP, TIFF, WebP)
   - Extracts image metadata (size, dimensions, format)
   - Generates image hashes for duplicate detection
   - Stores processed images in a permanent storage directory

3. **Metrics and Monitoring**
   - Tracks processing performance metrics
   - Monitors submission status distribution
   - Records error types and frequencies
   - Exposes Prometheus metrics endpoint

## Configuration

The service can be configured using environment variables:

```env
CONSUMER_GROUP=processing_workers
PROCESSING_TIMEOUT=120s
MAX_MEMORY_PER_WORKER=100MB
PERMANENT_STORAGE_DIR=uploads
BATCH_SIZE=10
POLL_INTERVAL=1s
WORKERS=10
REDIS_URL=redis://redis:6379
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| CONSUMER_GROUP | Redis consumer group name | processing_workers |
| PROCESSING_TIMEOUT | Maximum time for task processing | 120s |
| MAX_MEMORY_PER_WORKER | Memory limit per worker | 100MB |
| PERMANENT_STORAGE_DIR | Directory for processed images | uploads |
| BATCH_SIZE | Number of tasks to fetch per batch | 10 |
| POLL_INTERVAL | Interval between Redis polls | 1s |
| WORKERS | Number of concurrent workers | 10 |

## Deployment

The service can be deployed using Docker Compose:

```bash
docker-compose up -d
```

### Dependencies

- Redis (for task queue and message broker)
- PostgreSQL (for submission storage)
- Prometheus (for metrics collection)

## Processing Flow

1. **Task Reception**
   - Tasks are received via Redis streams
   - Each task contains submission metadata and image data

2. **Validation Phase**
   - Image format validation
   - Size and dimension checks
   - Duplicate detection using image hashing
   - EXIF data extraction and validation

3. **Storage Phase**
   - Image storage in permanent directory
   - Metadata storage in database
   - Generation of submission record

4. **Acknowledgment**
   - Successful tasks are acknowledged in Redis
   - Failed tasks are moved to DLQ for investigation
   - Metrics are updated

## Error Handling

The service implements robust error handling:

- **Retries**: Failed tasks are retried with backoff
- **DLQ**: Permanently failed tasks go to Dead Letter Queue
- **Monitoring**: Error types are tracked and monitored
- **Resource Protection**: Memory limits prevent OOM conditions

## Metrics

Available Prometheus metrics:

- `submissions_processed_total`
- `submissions_failed_total`
- `processing_duration_seconds`
- `avg_processing_time_seconds`
- Error type distribution
- Submission status distribution

## Development

### Prerequisites

- Go 1.21 or higher
- Redis
- PostgreSQL
- Docker and Docker Compose

### Running Locally

1. Clone the repository
2. Set up environment variables
3. Run dependencies:
   ```bash
   docker-compose up redis postgres prometheus
   ```
4. Run the service:
   ```bash
   go run main.go
   ```

### Running Tests

```bash
make test
```

### Development Mode

Using Air for live reload:
```bash
air -c .air.toml
```

## Project Structure

```
.
├── apputils/        # Utility functions
├── config/         # Configuration
├── infra/         # Infrastructure code
├── kafka/         # Kafka integration
├── models/        # Data models
├── monitoring/    # Metrics and monitoring
├── services/      # Core business logic
└── store/         # Data storage layer
```