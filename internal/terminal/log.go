package terminal

import (
	"io"
	"log/slog"
	"os"
)

// Logger returns the diagnostic logger that writes records to out: a
// human-readable record when out is a terminal and one JSON object per line
// otherwise. LOG_FORMAT=human or LOG_FORMAT=json overrides that choice; any
// other value is read as unset. The level is info.
func Logger(out io.Writer) *slog.Logger {
	options := &slog.HandlerOptions{Level: slog.LevelInfo}
	switch os.Getenv("LOG_FORMAT") {
	case "human":
		return slog.New(slog.NewTextHandler(out, options))
	case "json":
		return slog.New(slog.NewJSONHandler(out, options))
	}
	if file, ok := out.(*os.File); ok && Interactive(file) {
		return slog.New(slog.NewTextHandler(out, options))
	}
	return slog.New(slog.NewJSONHandler(out, options))
}
