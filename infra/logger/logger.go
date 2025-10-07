package logger

import (
	"bytes"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

var _logger = logrus.New()

// InitLogger initializes the package logger (replaces init to satisfy linters)
func InitLogger() {
	_logger.Level = logrus.InfoLevel
	_logger.Formatter = &formatter{}

	_logger.SetReportCaller(true)
}

func SetLogLevel(level logrus.Level) {
	_logger.Level = level
}

type Fields logrus.Fields

// Debugf logs a message at level Debug on the standard logger.
func Debugf(format string, args ...interface{}) {
	if _logger.Level >= logrus.DebugLevel {
		entry := _logger.WithFields(logrus.Fields{})
		entry.Debugf(format, args...)
	}
}

// Infof logs a message at level Info on the standard logger.
func Infof(format string, args ...interface{}) {
	if _logger.Level >= logrus.InfoLevel {
		entry := _logger.WithFields(logrus.Fields{})
		entry.Infof(format, args...)
	}
}

// Warnf logs a message at level Warn on the standard logger.
func Warnf(format string, args ...interface{}) {
	if _logger.Level >= logrus.WarnLevel {
		entry := _logger.WithFields(logrus.Fields{})
		entry.Warnf(format, args...)
	}
}

// Errorf logs a message at level Error on the standard logger.
func Errorf(format string, args ...interface{}) {
	if _logger.Level >= logrus.ErrorLevel {
		entry := _logger.WithFields(logrus.Fields{})
		entry.Errorf(format, args...)
	}
}

// Fatalf logs a message at level Fatal on the standard logger.
func Fatalf(format string, args ...interface{}) {
	if _logger.Level >= logrus.FatalLevel {
		entry := _logger.WithFields(logrus.Fields{})
		entry.Fatalf(format, args...)
	}
}

// Formatter implements logrus.Formatter interface.
type formatter struct {
	prefix string
}

// Format building log message.
func (f *formatter) Format(entry *logrus.Entry) ([]byte, error) {
	var sb bytes.Buffer

	sb.WriteString(strings.ToUpper(entry.Level.String()))
	sb.WriteString(" ")
	sb.WriteString(entry.Time.Format(time.RFC3339))
	sb.WriteString(" ")
	sb.WriteString(f.prefix)
	sb.WriteString(entry.Message)

	return sb.Bytes(), nil
}
