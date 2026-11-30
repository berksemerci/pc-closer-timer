package logging

import (
	"context"

	"codnect.io/logy"
)

// Logger is the application's small logging boundary. Keeping Logy behind it
// avoids coupling the timer, power, and UI packages to a concrete logger.
type Logger struct {
	delegate *logy.Logger
}

func New(name string) *Logger {
	if name == "" {
		name = "pc-closer"
	}
	return &Logger{delegate: logy.Named(name)}
}

func (l *Logger) Info(ctx context.Context, message string, args ...any) {
	l.delegate.I(ctx, message, args...)
}

func (l *Logger) Warn(ctx context.Context, message string, args ...any) {
	l.delegate.W(ctx, message, args...)
}

func (l *Logger) Error(ctx context.Context, message string, args ...any) {
	l.delegate.E(ctx, message, args...)
}

func (l *Logger) Debug(ctx context.Context, message string, args ...any) {
	l.delegate.D(ctx, message, args...)
}

func (l *Logger) Name() string {
	return l.delegate.Name()
}
