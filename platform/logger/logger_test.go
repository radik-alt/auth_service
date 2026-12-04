package logger

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/radik-alt/auth_service/platform/requestid"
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

func TestRequestID(t *testing.T) {
	var buf bytes.Buffer

	log, err := New(&buf, "user", "info")
	if err != nil {
		t.Fatal(err)
	}
	ctx := requestid.NewContext(context.Background(), "abc")

	log.InfoContext(ctx, "hello")
	if !strings.Contains(buf.String(), `"request_id":"abc"`) {
		t.Errorf("no request_id: %s", buf.String())
	}

	// обёртка не должна теряться, когда из логгера делают новый
	buf.Reset()
	log.WithGroup("http").InfoContext(ctx, "hello")
	if !strings.Contains(buf.String(), `"request_id":"abc"`) {
		t.Errorf("no request_id after WithGroup: %s", buf.String())
	}

	// вне запроса id нет, пустое поле не пишем
	buf.Reset()
	log.InfoContext(context.Background(), "hello")
	if strings.Contains(buf.String(), "request_id") {
		t.Errorf("unexpected request_id: %s", buf.String())
	}
}
