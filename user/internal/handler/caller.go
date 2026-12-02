package handler

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const callerIDMetadataKey = "x-user-id"

func requireOwner(ctx context.Context, userID string) error {
	caller, err := callerID(ctx)
	if err != nil {
		return err
	}
	if caller != userID {
		return status.Error(codes.PermissionDenied, "cannot modify another user")
	}
	return nil
}

func callerID(ctx context.Context) (string, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get(callerIDMetadataKey)
	if len(values) == 0 || values[0] == "" {
		return "", status.Error(codes.Unauthenticated, "unauthenticated")
	}
	return values[0], nil
}
