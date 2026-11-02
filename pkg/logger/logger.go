package logger

import (
	"context"
	"io"
	"os"

	"github.com/rs/zerolog"
)

type Logger interface {
	Info(ctx context.Context, msg string, fields ...map[string]any)
	Error(ctx context.Context, msg string, err error, fields ...map[string]any)
	Fatal(ctx context.Context, msg string, err error, fields ...map[string]any)
}

type appLogger struct {
	logger zerolog.Logger
}

func New(output io.Writer) Logger {
	if output == nil {
		output = os.Stdout
	}

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs
	zerolog.TimestampFieldName = "timestamp"
	zerolog.LevelFieldName = "level"
	zerolog.MessageFieldName = "message"
	zerolog.CallerFieldName = "caller"

	log := zerolog.New(output).
		With().
		Timestamp().
		CallerWithSkipFrameCount(3).
		Logger()

	return &appLogger{logger: log}
}

func (l *appLogger) appendFields(event *zerolog.Event, fields ...map[string]any) *zerolog.Event {
	for _, f := range fields {
		for k, v := range f {
			event -= event.Interface(k, v)
		}
	}
	return event
}
