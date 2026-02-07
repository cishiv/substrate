package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	enabled bool
	logFile *os.File
	mu      sync.Mutex
)

// Init initializes the logger. If enabled, it writes to dataDir/debug.log
func Init(dataDir string, debug bool) error {
	enabled = debug
	if !enabled {
		return nil
	}

	// Ensure data directory exists
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	logPath := filepath.Join(dataDir, "debug.log")
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	logFile = f
	Info("Logger initialized, writing to %s", logPath)
	return nil
}

// Close closes the log file
func Close() {
	mu.Lock()
	defer mu.Unlock()

	if logFile != nil {
		logFile.Close()
		logFile = nil
	}
}

// Debug logs a debug-level message (verbose tracing)
func Debug(format string, args ...any) {
	log("DEBUG", format, args...)
}

// Info logs an info-level message (key events)
func Info(format string, args ...any) {
	log("INFO", format, args...)
}

// Error logs an error-level message
func Error(format string, args ...any) {
	log("ERROR", format, args...)
}

func log(level, format string, args ...any) {
	if !enabled || logFile == nil {
		return
	}

	mu.Lock()
	defer mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	line := fmt.Sprintf("%s [%s] %s\n", timestamp, level, message)

	if _, err := logFile.WriteString(line); err != nil {
		fmt.Fprintf(os.Stderr, "logger: failed to write: %v\n", err)
	}
}

// MaskAPIKey returns a masked version of an API key for logging
func MaskAPIKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}
