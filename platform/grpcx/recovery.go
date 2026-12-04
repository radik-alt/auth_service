package grpcx

import (
	"context"
	"log/slog"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UnaryServerRecovery превращает панику в handler в ошибку Internal, чтобы она не уронила весь сервис.
// Подключать после UnaryServerLogging: тогда упавший вызов тоже попадёт в лог.
func UnaryServerRecovery(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp any, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = panicError(ctx, info.FullMethod, p)
		}
	}()

	return handler(ctx, req)
}

// StreamServerRecovery делает то же для стримов.
func StreamServerRecovery(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = panicError(ss.Context(), info.FullMethod, p)
		}
	}()

	return handler(srv, ss)
}

func panicError(ctx context.Context, method string, p any) error {
	slog.ErrorContext(ctx, "panic", "method", method, "panic", p, "stack", string(debug.Stack()))
	return status.Error(codes.Internal, "internal error")
}
