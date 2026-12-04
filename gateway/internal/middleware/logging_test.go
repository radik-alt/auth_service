package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/radik-alt/auth_service/platform/logger"
)

func TestLogging(t *testing.T) {
	tests := map[string]struct {
		handler http.HandlerFunc
		want    []string
	}{
		"статус по умолчанию": {
			func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) },
			[]string{`"status":200`, `"level":"INFO"`},
		},
		"ошибка клиента": {
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) },
			[]string{`"status":401`, `"level":"INFO"`},
		},
		"поломка": {
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) },
			[]string{`"status":503`, `"level":"ERROR"`},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			lg, err := logger.New(&buf, "gateway", "info")
			if err != nil {
				t.Fatal(err)
			}
			prev := slog.Default()
			slog.SetDefault(lg)
			t.Cleanup(func() { slog.SetDefault(prev) })

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/v1/users/x?token=secret", nil)
			RequestID(Logging(tt.handler)).ServeHTTP(rec, req)

			out := buf.String()
			id := rec.Header().Get(requestIDHeader)
			want := append(tt.want, `"method":"GET"`, `"path":"/api/v1/users/x"`, `"request_id":"`+id+`"`)
			for _, part := range want {
				if !strings.Contains(out, part) {
					t.Errorf("no %s in %s", part, out)
				}
			}
			if strings.Contains(out, "secret") {
				t.Errorf("query must not be logged: %s", out)
			}
		})
	}
}
