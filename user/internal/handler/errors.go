package handler

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/radik-alt/auth_service/user/internal/model"
)

func toStatusError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, model.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, model.ErrEmailTaken),
		errors.Is(err, model.ErrUsernameTaken),
		errors.Is(err, model.ErrPhoneTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, model.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, model.ErrUserBlocked):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, model.ErrAvatarEmpty),
		errors.Is(err, model.ErrAvatarTooLarge),
		errors.Is(err, model.ErrAvatarInvalidType),
		errors.Is(err, model.ErrAvatarBadDimensions):
		return status.Error(codes.InvalidArgument, err.Error())
	}

	if st, ok := status.FromError(err); ok {
		return st.Err()
	}

	slog.ErrorContext(ctx, "internal error", "error", err)
	return status.Error(codes.Internal, "internal error")
}

func requiredField(name string) error {
	return status.Errorf(codes.InvalidArgument, "%s is required", name)
}

func invalidField(name, reason string) error {
	return status.Errorf(codes.InvalidArgument, "%s: %s", name, reason)
}
