package handler

import (
	"context"

	"github.com/radik-alt/auth_service/user/internal/handler/convertor"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

func (handler *userHandler) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.User, error) {
	userID := req.GetUserId()
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	user, err := handler.service.GetUser(ctx, userID)
	if err != nil {
		return nil, toStatusError(err)
	}

	return convertor.MapUserToProto(user), nil
}
