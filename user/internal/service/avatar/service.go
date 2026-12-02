package avatar

import (
	"context"
	"time"

	"github.com/radik-alt/auth_service/user/internal/model"
)

type AvatarRepository interface {
	SetHasAvatar(ctx context.Context, userID string, hasAvatar bool) (*model.User, error)
}

type Storage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
	Delete(ctx context.Context, key string) error
}
