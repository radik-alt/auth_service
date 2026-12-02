package user

import (
	"context"

	"github.com/radik-alt/auth_service/user/internal/model"
)

func (service *userService) GetUser(ctx context.Context, userID string) (*model.User, error) {
	user, err := service.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user, err = service.avatarService.WithAvatarURL(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
