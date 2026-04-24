// Package logging provides minimal structured log setup. Full event taxonomy is added with workspace work.
package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// NewDefault returns a logger that writes to stderr, level from env `LOG` or `log_level` (default info).
// Values: debug, info, warn, error.
func NewDefault() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: levelFromEnv()}))
}

// NewTo writes structured logs to w (e.g. tests or file).
func NewTo(w io.Writer) *slog.Logger {
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: levelFromEnv()}))
}

func levelFromEnv() slog.Level {
	s := os.Getenv("BLACKFRAME_LOG")
	if s == "" {
		s = os.Getenv("LOG")
	}
	switch strings.ToLower(s) {
	case "debug", "d":
		return slog.LevelDebug
	case "warn", "w":
		return slog.LevelWarn
	case "error", "e", "err":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
