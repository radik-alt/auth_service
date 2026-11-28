package user

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/radik-alt/auth_service/user/internal/model"
	valid "github.com/radik-alt/auth_service/user/internal/service/user/avatarvalidation"
)

const avatarURLTTL = 15 * time.Minute

type AvatarStorage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
	Delete(ctx context.Context, key string) error // идемпотентно: нет объекта — не ошибка
}

type AvatarUserRepository interface {
	SaveAvatar(ctx context.Context, userID, avatarUrl string, time time.Time) error
}

type avatarUserService struct {
	storage AvatarStorage
	users   AvatarUserRepository
}

func NewAvatarUserService(storage AvatarStorage, users AvatarUserRepository) *avatarUserService {
	return &avatarUserService{
		storage: storage,
		users:   users,
	}
}

func (a *avatarUserService) Save(ctx context.Context, userID string, r io.Reader) (*model.User, error) {
	data, err := valid.ReadAvatar(r)
	if err != nil {
		return nil, err
	}

	contentType, err := valid.ValidateFile(data)
	if err != nil {
		return nil, err
	}

	if err := a.storage.Put(ctx, avatarKey(userID), data, contentType); err != nil {
		return nil, fmt.Errorf("put avatar: %w", err)
	}

	return nil, nil
}

func avatarKey(userID string) string {
	return "users/" + userID + "/avatar"
}

func (a *avatarUserService) Get(ctx context.Context, userID string) ([]byte, error) {
	return nil, nil
}
