package logger

import (
	"log/slog"
	"os"
)

func New(env string) *slog.Logger {
	var handler slog.Handler
	if env == "local" {
		handler = slog.NewTextHandler(os.Stdout, nil)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	}

	return slog.New(handler)
}

func Default() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, nil))
}
