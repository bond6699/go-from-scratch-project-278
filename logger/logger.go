package logger

import (
	"log/slog"
	"os"
)

var Log = slog.Default()

func Init() {
	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}

	handler := slog.NewTextHandler(os.Stdout, opts)

	Log = slog.New(handler)
}
