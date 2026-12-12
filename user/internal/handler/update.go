package handler

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/radik-alt/auth_service/user/internal/model"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

func (handler *userHandler) UpdateUser(
	ctx context.Context,
	request *userv1.UpdateUserRequest,
) (*userv1.User, error) {
	userID := request.GetUserId()
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	if err := requireOwner(ctx, userID); err != nil {
		return nil, err
	}

	params, err := buildUpdateParams(request)
	if err != nil {
		return nil, err
	}

	user, err := handler.userService.UpdateUser(ctx, userID, params)
	if err != nil {
		return nil, toStatusError(ctx, err)
	}

	return mapUserToProto(user), nil
}

func buildUpdateParams(request *userv1.UpdateUserRequest) (model.UpdateUserParams, error) {
	var params model.UpdateUserParams

	if request.Username == nil && request.Phone == nil && request.Bio == nil {
		return params, status.Error(codes.InvalidArgument, "nothing to update")
	}

	if request.Username != nil {
		username := strings.TrimSpace(request.GetUsername())
		if err := validateUsername(username); err != nil {
			return params, err
		}
		params.Username = &username
	}

	if request.Phone != nil {
		phone := strings.TrimSpace(request.GetPhone())
		if phone != "" {
			if err := validatePhone(&phone); err != nil {
				return params, err
			}
		}
		params.Phone = &phone
	}

	if request.Bio != nil {
		bio := strings.TrimSpace(request.GetBio())
		if err := validateBio(bio); err != nil {
			return params, err
		}
		params.Bio = &bio
	}

	return params, nil
}
