package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestLoggerOutput(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf)
	ctx := WithTraceID(context.Background(), "test")

	log.Info(ctx, "test1")

	output := buf.String()

	jsons := json.Valid([]byte(output))
	if !jsons {
		t.Fatalf("json not valid")
	}

	parsedMap := make(map[string]any)
	err := json.Unmarshal([]byte(output), &parsedMap)
	if err != nil {
		t.Errorf("error unmarshaling output: %v", err)
	}
	if parsedMap["level"] != "info" {
		t.Fatalf("log level not valid")
	}
	if parsedMap["trace_id"] != "test" {
		t.Fatalf("trace id not valid")
	}
}

func TestCallerSkipFrameCount(t *testing.T) {
	var buf bytes.Buffer
	log := New(&buf)
	ctx := WithTraceID(context.Background(), "test")

	log.Info(ctx, "checking caller location")

	parsedMap := make(map[string]any)
	err := json.Unmarshal(buf.Bytes(), &parsedMap)
	if err != nil {
		t.Errorf("error unmarshaling output: %v", err)
	}
	callerStr, ok := parsedMap["caller"].(string)
	if !ok {
		t.Fatalf("caller not found")
	}
	if !strings.Contains(callerStr, "logger_test.go") {
		t.Fatalf("logger dont poiting to current file")
	}
	if strings.Contains(callerStr, "logger.go"){
		t.Fatalf("logger pointing in wrong direction")
	}
}
