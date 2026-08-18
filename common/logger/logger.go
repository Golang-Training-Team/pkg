// Package logger provides shared structured logging for FinCard services and workers.
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"
)

const redactedValue = "[REDACTED]"

var sensitiveAttrNames = map[string]struct{}{
	"authorization": {},
	"card_number":   {},
	"cvv":           {},
	"password":      {},
	"token":         {},
}

// Config configures a Logger.
type Config struct {
	Level  slog.Leveler
	Output io.Writer
}

func (config Config) withDefaults() Config {
	if config.Output == nil {
		config.Output = os.Stdout
	}
	if config.Level == nil {
		config.Level = slog.LevelInfo
	}
	return config
}

func (config Config) newHandler() slog.Handler {
	config = config.withDefaults()
	base := slog.NewJSONHandler(config.Output, &slog.HandlerOptions{
		AddSource: true,
		Level:     config.Level,
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			if len(groups) == 0 && attr.Key == slog.TimeKey {
				return slog.String(slog.TimeKey, attr.Value.Time().UTC().Format(time.RFC3339))
			}
			return redactSensitiveAttr(attr)
		},
	})
	return newContextHandler(base)
}

// New constructs a JSON logger without changing the process-wide default logger.
func New(config Config) (*slog.Logger, error) {
	return slog.New(config.newHandler()), nil
}

// SetDefault installs log as both this package's and log/slog's default logger.
func SetDefault(log *slog.Logger) {
	slog.SetDefault(log)
}

// Default returns the process-wide default logger.
func Default() *slog.Logger {
	return slog.Default()
}

// DebugContext logs at debug level using the default logger.
func DebugContext(ctx context.Context, msg string, args ...any) {
	logContext(ctx, slog.LevelDebug, msg, args...)
}

// InfoContext logs at info level using the default logger.
func InfoContext(ctx context.Context, msg string, args ...any) {
	logContext(ctx, slog.LevelInfo, msg, args...)
}

// WarnContext logs at warn level using the default logger.
func WarnContext(ctx context.Context, msg string, args ...any) {
	logContext(ctx, slog.LevelWarn, msg, args...)
}

// ErrorContext logs at error level using the default logger.
func ErrorContext(ctx context.Context, msg string, args ...any) {
	logContext(ctx, slog.LevelError, msg, args...)
}

func logContext(ctx context.Context, level slog.Level, msg string, args ...any) {
	ctx = nonNilContext(ctx)
	handler := Default().Handler()
	if !handler.Enabled(ctx, level) {
		return
	}

	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])
	record := slog.NewRecord(time.Now(), level, msg, pcs[0])
	record.Add(args...)
	_ = handler.Handle(ctx, record)
}

func redactSensitiveAttr(attr slog.Attr) slog.Attr {
	if _, sensitive := sensitiveAttrNames[strings.ToLower(attr.Key)]; sensitive {
		return slog.String(attr.Key, redactedValue)
	}
	return attr
}
