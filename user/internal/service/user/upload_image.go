package user

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/radik-alt/auth_service/user/internal/model"
	"github.com/radik-alt/auth_service/user/internal/service"
	validation "github.com/radik-alt/auth_service/user/internal/service/user/avatarvalidation"
)

const avatarURLTTL = 60 * time.Minute

type AvatarStorage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
	Delete(ctx context.Context, key string) error // идемпотентно: нет объекта — не ошибка
}

type AvatarUserRepository interface {
	SetHasAvatar(ctx context.Context, userID string, hasAvatar bool) (*model.User, error)
}

type avatarUserService struct {
	storage AvatarStorage
	users   AvatarUserRepository
}

func NewAvatarUserService(storage AvatarStorage, users AvatarUserRepository) service.AvatarUserService {
	return &avatarUserService{
		storage: storage,
		users:   users,
	}
}

func (a *avatarUserService) UploadImage(ctx context.Context, userID string, r io.Reader) (*model.User, error) {
	data, err := validation.ReadFileAndValidateSize(r)
	if err != nil {
		return nil, err
	}

	contentType, err := validation.ValidateFile(data)
	if err != nil {
		return nil, err
	}

	if err := a.storage.Put(ctx, avatarKey(userID), data, contentType); err != nil {
		return nil, fmt.Errorf("put avatar: %w", err)
	}

	user, err := a.users.SetHasAvatar(ctx, userID, true)
	if err != nil {
		return nil, mapRepoError(err)
	}

	user, err = a.withAvatarURL(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (a *avatarUserService) withAvatarURL(ctx context.Context, user *model.User) (*model.User, error) {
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
