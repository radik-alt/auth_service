package handler

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/radik-alt/auth_service/auth/internal/service"
)

func toStatusError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidToken):
		return status.Error(codes.Unauthenticated, "invalid or expired token")
	case errors.Is(err, service.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, "invalid email or password")
	case errors.Is(err, service.ErrUserBlocked):
		return status.Error(codes.PermissionDenied, "user is blocked")
	case errors.Is(err, service.ErrUserServiceUnavailable):
		slog.ErrorContext(ctx, "user service unavailable", "error", err)
		return status.Error(codes.Unavailable, "service temporarily unavailable")
	}

	slog.ErrorContext(ctx, "internal error", "error", err)
	return status.Error(codes.Internal, "internal error")
}

func requiredField(name string) error {
	return status.Errorf(codes.InvalidArgument, "%s is required", name)
}
