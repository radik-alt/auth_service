package grpcx

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/radik-alt/auth_service/platform/logger"
	"github.com/radik-alt/auth_service/platform/requestid"
)

type fakeStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s fakeStream) Context() context.Context { return s.ctx }

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	lg, err := logger.New(&buf, "test", "info")
	if err != nil {
		t.Fatal(err)
	}
	prev := slog.Default()
	slog.SetDefault(lg)
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

func assertContains(t *testing.T, out string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(out, p) {
			t.Errorf("no %s in %s", p, out)
		}
	}
}

func incoming(id string) context.Context {
	return metadata.NewIncomingContext(context.Background(), metadata.Pairs(requestIDKey, id))
}

func TestUnaryServerLogging(t *testing.T) {
	tests := map[string]struct {
		err   error
		code  string
		level string
	}{
		"успех":          {nil, "OK", "INFO"},
		"ошибка клиента": {status.Error(codes.Unauthenticated, "no"), "Unauthenticated", "INFO"},
		"поломка":        {status.Error(codes.Internal, "boom"), "Internal", "ERROR"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			buf := captureLogs(t)
			var gotID string

			info := &grpc.UnaryServerInfo{FullMethod: "/svc/Do"}
			_, err := UnaryServerRequestID(incoming("abc"), nil, info,
				func(ctx context.Context, req any) (any, error) {
					return UnaryServerLogging(ctx, req, info, func(ctx context.Context, _ any) (any, error) {
						gotID = requestid.FromContext(ctx)
						return nil, tt.err
					})
				})

			if !errors.Is(err, tt.err) {
				t.Errorf("error changed: got %v, want %v", err, tt.err)
			}
			if gotID != "abc" {
				t.Errorf("handler got id %q", gotID)
			}
			assertContains(t, buf.String(), `"request_id":"abc"`, `"method":"/svc/Do"`,
				`"code":"`+tt.code+`"`, `"level":"`+tt.level+`"`, `"duration_ms":`)
		})
	}
}

func TestStreamServerLogging(t *testing.T) {
	buf := captureLogs(t)
	var gotID string

	info := &grpc.StreamServerInfo{FullMethod: "/svc/Up"}
	err := StreamServerRequestID(nil, fakeStream{ctx: incoming("abc")}, info,
		func(srv any, ss grpc.ServerStream) error {
			return StreamServerLogging(srv, ss, info, func(_ any, ss grpc.ServerStream) error {
				gotID = requestid.FromContext(ss.Context())
				return nil
			})
		})
	if err != nil {
		t.Fatal(err)
	}

	if gotID != "abc" {
		t.Errorf("handler got id %q", gotID)
	}
	assertContains(t, buf.String(), `"request_id":"abc"`, `"method":"/svc/Up"`, `"code":"OK"`)
}
