package aethersdk

import (
	"context"
	"log/slog"
)

// Logger writes structured plugin logs using Go's standard logging package.
// Set Logger to a plugin-specific slog.Logger to route logs to the host.
type Logger struct{ logger *slog.Logger }

func NewLogger(logger *slog.Logger) *Logger { return &Logger{logger: logger} }
func (l *Logger) target() *slog.Logger {
	if l != nil && l.logger != nil {
		return l.logger
	}
	return slog.Default()
}
func (l *Logger) Debug(message string, attrs ...any) { l.target().Debug(message, attrs...) }
func (l *Logger) Info(message string, attrs ...any)  { l.target().Info(message, attrs...) }
func (l *Logger) Warn(message string, attrs ...any)  { l.target().Warn(message, attrs...) }
func (l *Logger) Error(message string, attrs ...any) { l.target().Error(message, attrs...) }
func (l *Logger) DebugContext(ctx context.Context, message string, attrs ...any) {
	l.target().DebugContext(ctx, message, attrs...)
}
func (l *Logger) InfoContext(ctx context.Context, message string, attrs ...any) {
	l.target().InfoContext(ctx, message, attrs...)
}
func (l *Logger) WarnContext(ctx context.Context, message string, attrs ...any) {
	l.target().WarnContext(ctx, message, attrs...)
}
func (l *Logger) ErrorContext(ctx context.Context, message string, attrs ...any) {
	l.target().ErrorContext(ctx, message, attrs...)
}
