package main

import (
	"database/sql"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"processing_service/config"
	"processing_service/infra/database"
	"processing_service/infra/logger"
	"processing_service/infra/redis"
	_ "processing_service/models"
	"processing_service/monitoring"
	"processing_service/services"
	"processing_service/store"
)

func main() {
	environment := flag.String("e", "development", "Environment to run in")
	flag.Usage = func() {
		logger.Errorf("Usage: server -e {mode}")
		os.Exit(1)
	}
	flag.Parse()

	config.Init(*environment)

	c := config.GetConfig()

	// Initialize logger and metrics
	logger.InitLogger()
	monitoring.RegisterMetrics()

	logger.Infof("hello")
	// Set timezone
	c.SetDefault("SERVER_TIMEZONE", "Africa/Lagos")
	serverTimezone := c.GetString("SERVER_TIMEZONE")
	logger.Infof("time: %s", serverTimezone)

	loc, err := time.LoadLocation(serverTimezone)
	if err != nil {
		logger.Warnf("Failed to load timezone %s, using UTC: %v", serverTimezone, err)

		loc = time.UTC
	}

	time.Local = loc

	// Get database configuration
	dsn := config.DbConfiguration()

	logger.Infof("Attempting to connect to database...")

	if err := database.DbConnection(dsn); err != nil {
		logger.Fatalf("database DbConnection error: %s", err)
	}

	if err := redis.Connection(); err != nil {
		logger.Fatalf("redis connection error: %s", err)
	}

	// Initialize processor
	processorConfig := services.ProcessorConfig{
		ConsumerGroup:       c.GetString("CONSUMER_GROUP"),
		ProcessingTimeout:   c.GetDuration("PROCESSING_TIMEOUT"),
		MaxMemoryPerWorker:  c.GetInt64("MAX_MEMORY_PER_WORKER"),
		PermanentStorageDir: c.GetString("PERMANENT_STORAGE_DIR"),
		BatchSize:           c.GetInt("BATCH_SIZE"),
		PollInterval:        c.GetDuration("POLL_INTERVAL"),
		Workers:             c.GetInt("WORKERS"),
	}

	if processorConfig.ConsumerGroup == "" {
		processorConfig.ConsumerGroup = "processing_workers"
	}

	if processorConfig.ProcessingTimeout == 0 {
		processorConfig.ProcessingTimeout = 120 * time.Second
	}

	if processorConfig.MaxMemoryPerWorker == 0 {
		processorConfig.MaxMemoryPerWorker = 100 << 20 // 100MB
	}

	if processorConfig.PermanentStorageDir == "" {
		processorConfig.PermanentStorageDir = "uploads"
	}

	if processorConfig.BatchSize == 0 {
		processorConfig.BatchSize = 10
	}

	if processorConfig.PollInterval == 0 {
		processorConfig.PollInterval = 1 * time.Second
	}

	if processorConfig.Workers == 0 {
		processorConfig.Workers = 10
	}

	submissionStore := store.NewSubmissionStore()
	processor := services.NewProcessor(submissionStore, processorConfig)

	// Start monitoring (Prometheus + JSON endpoint)
	// Get the underlying *sql.DB from GORM
	var sqlDB *sql.DB

	gormDB := database.GetDB()
	if gormDB != nil {
		db, err := gormDB.DB()
		if err != nil {
			logger.Errorf("Failed to get underlying sql.DB: %v", err)

			sqlDB = nil
		} else {
			sqlDB = db
		}
	}

	monitorCfg := monitoring.MonitorConfig{
		RedisClient:      redis.GetRedis(),
		DB:               sqlDB,
		ProcessorMetrics: processor,
		PollInterval:     5 * time.Second,
		MetricsHTTPAddr:  ":9090",
		RedisKeyStream:   "submission_tasks",
	}

	if err := monitoring.StartMonitoring(monitorCfg); err != nil {
		logger.Errorf("failed to start monitoring: %v", err)
	}

	// Start processor in a goroutine
	go processor.Start()

	logger.Infof("Processor started with %d workers", processorConfig.Workers)

	// Set up graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Since there's no explicit server error channel, just wait for quit signal
	<-quit
	logger.Infof("Shutting down server...")

	// Stop the processor gracefully
	processor.Stop()

	// Close Redis connection
	redis.CloseRedis()

	// Close database connection - replace with your project's close func
	database.CloseDB()

	logger.Infof("Server shutdown complete")
}
