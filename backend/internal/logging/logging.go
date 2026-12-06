package logging

import (
	"encoding/json"
	"io"
	"os"
	"time"
)

type Logger struct{ out io.Writer }

func New(level string) *Logger {
	_ = level
	return &Logger{out: os.Stdout}
}

func (l *Logger) Event(category, event, correlationID string, fields map[string]any) {
	record := map[string]any{"category": category, "event": event, "timestamp": time.Now().UTC().Format(time.RFC3339Nano)}
	if correlationID != "" {
		record["correlation_id"] = correlationID
	}
	for k, v := range fields {
		record[k] = v
	}
	_ = json.NewEncoder(l.out).Encode(record)
}
