package user

import (
	"context"

	"github.com/radik-alt/auth_service/user/internal/model"
)

func (a *userService) GetUser(ctx context.Context, userID string) (*model.User, error) {
	user, err := a.userRepo.GetByUserId(ctx, userID)
	if err != nil {
		return nil, mapRepoError(err)
	}

	user, err = a.avatarService.WithAvatarURL(ctx, user)
	if err != nil {
		return nil, mapRepoError(err)
	}

	return user, nil
}
