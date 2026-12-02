package avatar

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/radik-alt/auth_service/user/internal/model"
	"github.com/radik-alt/auth_service/user/internal/service"
)

const avatarURLTTL = 60 * time.Minute

type avatarUserService struct {
	storage Storage
	users   AvatarRepository
}

func NewAvatarUserService(storage Storage, users AvatarRepository) service.AvatarService {
	return &avatarUserService{
		storage: storage,
		users:   users,
	}
}

func (a *avatarUserService) UploadImage(ctx context.Context, userID string, r io.Reader) (*model.User, error) {
	data, err := readFileAndValidateSize(r)
	if err != nil {
		return nil, err
	}

	contentType, err := validateFile(data)
	if err != nil {
		return nil, err
	}

	if err := a.storage.Put(ctx, avatarKey(userID), data, contentType); err != nil {
		return nil, fmt.Errorf("put avatar: %w", err)
	}

	user, err := a.users.SetHasAvatar(ctx, userID, true)
	if err != nil {
		return nil, err
	}

	user, err = a.WithAvatarURL(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (a *avatarUserService) WithAvatarURL(ctx context.Context, user *model.User) (*model.User, error) {
	if !user.HasAvatar {
		return user, nil
	}

	url, err := a.storage.PresignGet(ctx, avatarKey(user.ID), avatarURLTTL)
	if err != nil {
		return nil, fmt.Errorf("presign avatar: %w", err)
	}

	result := *user
	result.AvatarURL = url
	return &result, nil
}

func avatarKey(userID string) string {
	return "users/" + userID + "/avatar"
}
