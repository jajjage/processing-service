package monitoring

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"processing_service/infra/logger"
	redis_client "processing_service/infra/redis"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"github.com/shirou/gopsutil/v3/process"
)

var (
	queueLength = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "submission_queue_length",
		Help: "Number of messages in redis submission_tasks stream (XLEN).",
	})

	redisUsedMemoryBytes = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "redis_used_memory_bytes",
		Help: "Used memory in redis (bytes).",
	})

	dbConnectionsInUse = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "db_connections_in_use",
		Help: "Database connections currently in use.",
	})

	processorCPUPercent = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "processor_cpu_percent",
		Help: "Processor process CPU percent.",
	})

	processingHistogram = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "processor_processing_seconds",
		Help:    "Processing duration seconds for image processing (histogram buckets). Use histogram_quantile in Prometheus to get p50/p95/p99.",
		Buckets: prometheus.ExponentialBuckets(0.01, 2, 15),
	})

	processedTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "processor_processed_total",
		Help: "Total successfully processed submissions.",
	})

	failedTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "processor_failed_total",
		Help: "Total failed processing attempts.",
	})
)

// RegisterMetrics registers Prometheus metrics. Call this from main during startup.
func RegisterMetrics() {
	prometheus.MustRegister(queueLength)
	prometheus.MustRegister(redisUsedMemoryBytes)
	prometheus.MustRegister(dbConnectionsInUse)
	prometheus.MustRegister(processorCPUPercent)
	prometheus.MustRegister(processingHistogram)
	prometheus.MustRegister(processedTotal)
	prometheus.MustRegister(failedTotal)
}

// MetricsProvider interface for accessing processor metrics
type MetricsProvider interface {
	GetMetrics() map[string]interface{}
}

// MonitorConfig contains dependencies for the monitor
type MonitorConfig struct {
	RedisKeyStream   string
	RedisClient      *redis.Client
	DB               *sql.DB
	ProcessorMetrics MetricsProvider
	PollInterval     time.Duration
	MetricsHTTPAddr  string
	MonitorProcessID int
}

func StartMonitoring(cfg MonitorConfig) error {
	if cfg.RedisClient == nil {
		cfg.RedisClient = redis_client.GetRedis()
	}

	if cfg.PollInterval == 0 {
		cfg.PollInterval = 5 * time.Second
	}

	if cfg.MonitorProcessID == 0 {
		cfg.MonitorProcessID = os.Getpid()
	}

	http.Handle("/metrics", promhttp.Handler())
	http.HandleFunc("/internal/metrics-json", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		snapshot := snapshotMetrics(ctx, cfg)

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(snapshot); err != nil {
			logger.Errorf("Error encoding JSON response: %v", err)
		}
	})

	go func() {
		ticker := time.NewTicker(cfg.PollInterval)
		defer ticker.Stop()

		for {
			updateOnce(context.Background(), cfg)
			<-ticker.C
		}
	}()

	return nil
}

func updateRedisMetrics(ctx context.Context, client *redis.Client, keyStream string) {
	if client == nil {
		return
	}

	// Update queue length metric
	if xl, err := client.XLen(ctx, keyStream).Result(); err == nil {
		queueLength.Set(float64(xl))
	}

	// Update memory usage metric
	if info, err := client.Info(ctx, "memory").Result(); err == nil {
		updateRedisMemoryMetric(info)
	}
}

func updateRedisMemoryMetric(info string) {
	for _, line := range strings.Split(info, "\n") {
		if strings.HasPrefix(line, "used_memory:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				if v, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64); err == nil {
					redisUsedMemoryBytes.Set(v)
				}
			}
			break
		}
	}
}

func updateDBMetrics(db *sql.DB) {
	if db == nil {
		return
	}

	stats := db.Stats()
	dbConnectionsInUse.Set(float64(stats.InUse))
}

func updateProcessMetrics(pid int) {
	if pid == 0 {
		return
	}

	// Check if pid fits in int32 range before conversion
	if pid > 2147483647 || pid < -2147483648 {
		return // PID is outside int32 range
	}
	proc, err := process.NewProcess(int32(pid))
	if err == nil {
		if p, err := proc.Percent(0); err == nil {
			processorCPUPercent.Set(p)
		}
	}
}

func updateOnce(ctx context.Context, cfg MonitorConfig) {
	// Set default Redis key stream if not provided
	if cfg.RedisKeyStream == "" {
		cfg.RedisKeyStream = "submission_tasks"
	}

	// Update Redis metrics
	updateRedisMetrics(ctx, cfg.RedisClient, cfg.RedisKeyStream)

	// Update DB metrics
	updateDBMetrics(cfg.DB)

	// Update process metrics
	updateProcessMetrics(cfg.MonitorProcessID)

	// We expose totals/avg via JSON endpoint; Prometheus is driven by observations from processTask
	// Check if processor metrics are available through the interface
	if cfg.ProcessorMetrics != nil {
		_ = cfg.ProcessorMetrics // This ensures the interface is being used properly
		// Prometheus metrics for processor are updated via the ObserveProcessing, IncProcessed, IncFailed functions
		// These are called directly from the processor when tasks are processed
	}
}

func snapshotMetrics(ctx context.Context, cfg MonitorConfig) map[string]interface{} {
	out := map[string]interface{}{}

	if cfg.RedisClient == nil {
		cfg.RedisClient = redis_client.GetRedis()
	}

	// Get Redis metrics
	getRedisMetrics(ctx, cfg, out)

	// Get DB metrics
	getDBMetrics(cfg, out)

	// Get processor metrics
	getProcessorMetrics(cfg, out)

	// Get processor interface metrics
	getProcessorInterfaceMetrics(cfg, out)

	return out
}

// Helper function to get Redis metrics
func getRedisMetrics(ctx context.Context, cfg MonitorConfig, out map[string]interface{}) {
	if xl, err := cfg.RedisClient.XLen(ctx, "submission_tasks").Result(); err == nil {
		out["queue_length"] = xl
	} else {
		out["queue_length_error"] = err.Error()
	}

	if info, err := cfg.RedisClient.Info(ctx, "memory").Result(); err == nil {
		for _, line := range strings.Split(info, "\n") {
			if strings.HasPrefix(line, "used_memory:") {
				parts := strings.SplitN(line, ":", 2)
				if len(parts) == 2 {
					if v, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64); err == nil {
						out["redis_used_memory_bytes"] = v
					}
				}
			}
		}
	} else {
		out["redis_info_error"] = err.Error()
	}
}

// Helper function to get DB metrics
func getDBMetrics(cfg MonitorConfig, out map[string]interface{}) {
	if cfg.DB != nil {
		stats := cfg.DB.Stats()
		out["db_in_use"] = stats.InUse
		out["db_open_connections"] = stats.OpenConnections
	}
}

	// Helper function to get processor metrics
func getProcessorMetrics(cfg MonitorConfig, out map[string]interface{}) {
	if cfg.MonitorProcessID == 0 {
		cfg.MonitorProcessID = os.Getpid()
	}

	// Check if pid fits in int32 range before conversion
	if cfg.MonitorProcessID > 2147483647 || cfg.MonitorProcessID < -2147483648 {
		return // PID is outside int32 range
	}

	if proc, err := process.NewProcess(int32(cfg.MonitorProcessID)); err == nil {
		if p, err := proc.Percent(0); err == nil {
			out["processor_cpu_percent"] = p
		}
	}
}

// Helper function to get processor interface metrics
func getProcessorInterfaceMetrics(cfg MonitorConfig, out map[string]interface{}) {
	// Check if processor metrics are available through interface
	if cfg.ProcessorMetrics != nil {
		metrics := cfg.ProcessorMetrics.GetMetrics()
		if processed, ok := metrics["submissions_processed"]; ok {
			out["processor_submissions_processed"] = processed
		}

		if failed, ok := metrics["submissions_failed"]; ok {
			out["processor_submissions_failed"] = failed
		}

		if avgProcessing, ok := metrics["avg_processing_time"]; ok {
			out["processor_avg_processing_ns"] = avgProcessing
		}

		if totalProcessing, ok := metrics["total_processing_time"]; ok {
			out["processor_total_processing_ns"] = totalProcessing
		}
	}
}

// Exported helper functions for services package to call
func ObserveProcessing(d time.Duration) {
	processingHistogram.Observe(d.Seconds())
}

func IncProcessed() {
	processedTotal.Inc()
}

func IncFailed() {
	failedTotal.Inc()
}
