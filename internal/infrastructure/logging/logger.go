package logging

import (
	"os"
	"strings"

	"github.com/sirupsen/logrus"
)

type Logger struct {
	*logrus.Logger
}

func NewLogger(level, format, output string) *Logger {
	logger := logrus.New()

	// Set log level
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	logger.SetLevel(logLevel)

	// Set formatter
	switch strings.ToLower(format) {
	case "json":
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	case "text":
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	default:
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	}

	// Set output
	switch strings.ToLower(output) {
	case "stdout":
		logger.SetOutput(os.Stdout)
	case "stderr":
		logger.SetOutput(os.Stderr)
	default:
		if file, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666); err == nil {
			logger.SetOutput(file)
		} else {
			logger.SetOutput(os.Stdout)
			logger.Warnf("Failed to open log file %s, using stdout", output)
		}
	}

	return &Logger{Logger: logger}
}

func (l *Logger) WithField(key string, value interface{}) *logrus.Entry {
	return l.Logger.WithField(key, value)
}

func (l *Logger) WithFields(fields map[string]interface{}) *logrus.Entry {
	return l.Logger.WithFields(fields)
}

func (l *Logger) WithError(err error) *logrus.Entry {
	return l.Logger.WithError(err)
}

// Context-aware logging helpers
func (l *Logger) InfoContext(msg string, fields ...map[string]interface{}) {
	if len(fields) > 0 {
		l.Logger.WithFields(fields[0]).Info(msg)
	} else {
		l.Logger.Info(msg)
	}
}

func (l *Logger) ErrorContext(msg string, err error, fields ...map[string]interface{}) {
	if len(fields) > 0 {
		l.Logger.WithFields(fields[0]).WithError(err).Error(msg)
	} else {
		l.Logger.WithError(err).Error(msg)
	}
}

func (l *Logger) DebugContext(msg string, fields ...map[string]interface{}) {
	if len(fields) > 0 {
		l.Logger.WithFields(fields[0]).Debug(msg)
	} else {
		l.Logger.Debug(msg)
	}
}

func (l *Logger) WarnContext(msg string, fields ...map[string]interface{}) {
	if len(fields) > 0 {
		l.Logger.WithFields(fields[0]).Warn(msg)
	} else {
		l.Logger.Warn(msg)
	}
}

// GetLogger returns the underlying logrus.Logger
func (l *Logger) GetLogger() *logrus.Logger {
	return l.Logger
}
