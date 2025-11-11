package logger

import (
	"log/slog"
	"os"
)

func ConfigureLogger(debug bool) *slog.Logger {
	opts := &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				a.Value = slog.TimeValue(a.Value.Time().UTC())
			}
			return a
		},
	}

	logLevel := &slog.LevelVar{}

	switch debug {
	case true:
		logLevel.Set(slog.LevelDebug)
	default:
		logLevel.Set(slog.LevelInfo)
	}
	opts.Level = logLevel

	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	return logger
}
