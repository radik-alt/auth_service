package grpcx

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/radik-alt/auth_service/platform/requestid"
)

func UnaryServerRequestID(
	ctx context.Context, req any,
	_ *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
) (any, error) {
	return handler(contextWithRequestID(ctx), req)
}

func StreamServerRequestID(
	srv any, ss grpc.ServerStream,
	_ *grpc.StreamServerInfo, handler grpc.StreamHandler,
) error {
	return handler(srv, serverStream{ServerStream: ss, ctx: contextWithRequestID(ss.Context())})
}

func UnaryServerLogging(
	ctx context.Context, req any,
	info *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()

	resp, err := handler(ctx, req)

	logCall(ctx, info.FullMethod, start, err)
	return resp, err
}

func StreamServerLogging(
	srv any, ss grpc.ServerStream,
	info *grpc.StreamServerInfo, handler grpc.StreamHandler,
) error {
	start := time.Now()

	err := handler(srv, ss)

	logCall(ss.Context(), info.FullMethod, start, err)
	return err
}

type serverStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s serverStream) Context() context.Context { return s.ctx }

func contextWithRequestID(ctx context.Context) context.Context {
	values := metadata.ValueFromIncomingContext(ctx, requestIDKey)
	if len(values) == 0 {
		return ctx
	}
	return requestid.NewContext(ctx, values[0])
}

func logCall(ctx context.Context, method string, start time.Time, err error) {
	code := status.Code(err)
	slog.LogAttrs(ctx, levelFor(code), "grpc request",
		slog.String("method", method),
		slog.String("code", code.String()),
		slog.Int64("duration_ms", time.Since(start).Milliseconds()),
	)
}

func levelFor(code codes.Code) slog.Level {
	switch code {
	case codes.Internal, codes.Unknown, codes.DataLoss, codes.Unavailable:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
