package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	var buf bytes.Buffer

	log, err := New(&buf, "user", "info")
	if err != nil {
		t.Fatal(err)
	}

	log.Debug("hidden")
	log.Info("hello", "port", 8080)

	out := buf.String()
	if !strings.Contains(out, `"service":"user"`) {
		t.Errorf("no service field: %s", out)
	}
	if !strings.Contains(out, `"msg":"hello"`) {
		t.Errorf("info message is missing: %s", out)
	}
	if strings.Contains(out, "hidden") {
		t.Errorf("debug message must be filtered out: %s", out)
	}
}

func TestNewInvalidLevel(t *testing.T) {
	if _, err := New(&bytes.Buffer{}, "user", "abc"); err == nil {
		t.Fatal("expected error for unknown level")
	}
}
