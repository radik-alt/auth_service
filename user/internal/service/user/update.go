package user

import (
	"context"

	"github.com/radik-alt/auth_service/user/internal/model"
)

func (service *userService) UpdateUser(ctx context.Context, userID string, params model.UpdateUserParams) (*model.User, error) {
	user, err := service.userRepo.UpdateUser(ctx, userID, params)
	if err != nil {
		return nil, err
	}

	return user, nil
}
