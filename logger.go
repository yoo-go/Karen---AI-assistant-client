package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Level represents the severity of a log message.
type Level int

const (
	// LevelDebug logs everything, including detailed diagnostics.
	LevelDebug Level = iota
	// LevelInfo logs general operational events.
	LevelInfo
	// LevelWarn logs non-critical issues and warnings.
	LevelWarn
	// LevelError logs critical errors.
	LevelError
)

// String returns the textual representation of the log level.
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO "
	case LevelWarn:
		return "WARN "
	case LevelError:
		return "ERROR"
	default:
		return "?????"
	}
}

// color returns the ANSI color code for the log level.
func (l Level) color() string {
	switch l {
	case LevelDebug:
		return "\033[36m" // cyan
	case LevelInfo:
		return "\033[32m" // green
	case LevelWarn:
		return "\033[33m" // yellow
	case LevelError:
		return "\033[31m" // red
	default:
		return "\033[0m"
	}
}

// Logger is a thread-safe logger that writes to both console and a file.
type Logger struct {
	mu       sync.Mutex
	minLevel Level
	console  io.Writer
	file     *os.File
	filePath string
	maxSize  int64 // maximum file size in bytes before rotation
	color    bool
	prefix   string
}

// std is the global default logger instance.
var std = &Logger{
	minLevel: LevelDebug,
	console:  os.Stdout,
	color:    true,
	maxSize:  10 * 1024 * 1024, // 10 MB
}

// Init configures the global logger.
// logDir is the directory for the log file (created if needed); empty means console only.
// minLevel sets the minimum log level.
// useColor enables or disables colored console output.
func Init(logDir string, minLevel Level, useColor bool) error {
	std.mu.Lock()
	defer std.mu.Unlock()

	std.minLevel = minLevel
	std.color = useColor

	if logDir == "" {
		return nil
	}

	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return fmt.Errorf("logger: mkdir %s: %w", logDir, err)
	}

	std.filePath = filepath.Join(logDir, "app.log")
	f, err := os.OpenFile(std.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("logger: open %s: %w", std.filePath, err)
	}
	std.file = f

	std.console.Write([]byte(fmt.Sprintf(
		"%s[logger] log file: %s (level: %s)\033[0m\n",
		"\033[90m", std.filePath, minLevel.String(),
	)))
	return nil
}

// Close flushes and closes the log file if it is open.
func Close() {
	std.mu.Lock()
	defer std.mu.Unlock()
	if std.file != nil {
		_ = std.file.Sync()
		_ = std.file.Close()
		std.file = nil
	}
}

// SetPrefix sets the global prefix included in every log message.
func SetPrefix(p string) {
	std.mu.Lock()
	std.prefix = p
	std.mu.Unlock()
}

// Debug logs a message at the debug level.
func Debug(format string, args ...any) { std.log(LevelDebug, format, args...) }

// Info logs a message at the info level.
func Info(format string, args ...any) { std.log(LevelInfo, format, args...) }

// Warn logs a message at the warning level.
func Warn(format string, args ...any) { std.log(LevelWarn, format, args...) }

// Error logs a message at the error level.
func Error(format string, args ...any) { std.log(LevelError, format, args...) }

// ErrorErr logs an error with a prefix if the error is not nil.
func ErrorErr(prefix string, err error) {
	if err == nil {
		return
	}
	std.log(LevelError, "%s: %v", prefix, err)
}

// log writes a formatted log entry to console and file.
func (l *Logger) log(level Level, format string, args ...any) {
	if level < l.minLevel {
		return
	}

	msg := fmt.Sprintf(format, args...)
	now := time.Now()
	ts := now.Format("2006-01-02 15:04:05.000")

	src := "?"
	if _, file, line, ok := runtime.Caller(2); ok {
		parts := strings.Split(filepath.ToSlash(file), "/")
		if len(parts) > 2 {
			file = strings.Join(parts[len(parts)-2:], "/")
		}
		src = fmt.Sprintf("%s:%d", file, line)
	}

	prefix := l.prefix
	if prefix == "" {
		prefix = "app"
	}

	plain := fmt.Sprintf("%s %s [%s] %s: %s", ts, level.String(), prefix, src, msg)

	var line string
	if l.color {
		line = fmt.Sprintf(
			"\033[90m%s\033[0m %s%s\033[0m \033[90m[%s] %s:\033[0m %s\n",
			ts, level.color(), level.String(), prefix, src, msg,
		)
	} else {
		line = plain + "\n"
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// Write to console
	_, _ = l.console.Write([]byte(line))

	// Write to file
	if l.file != nil {
		// Rotate if file size exceeds the limit
		if l.maxSize > 0 {
			if st, err := l.file.Stat(); err == nil && st.Size() >= l.maxSize {
				l.rotateLocked()
			}
		}
		if l.file != nil {
			_, _ = l.file.WriteString(plain + "\n")
		}
	}
}

// rotateLocked rotates the log file by renaming the current file to .old and creating a new one.
// It must be called with l.mu held.
func (l *Logger) rotateLocked() {
	_ = l.file.Close()
	backup := l.filePath + ".old"
	_ = os.Remove(backup)
	_ = os.Rename(l.filePath, backup)

	f, err := os.OpenFile(l.filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		l.file = nil
		return
	}
	l.file = f
}
