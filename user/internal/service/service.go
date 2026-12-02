package service

import (
	"context"
	"io"

	"github.com/radik-alt/auth_service/user/internal/model"
)

type UserService interface {
	CreateUser(ctx context.Context, input model.CreateUserInput) (*model.User, error)
	UpdateUser(ctx context.Context, userID string, params model.UpdateUserParams) (*model.User, error)
	VerifyCredentials(ctx context.Context, email, password string) (*model.User, error)
	GetUser(ctx context.Context, userID string) (*model.User, error)
}

type AvatarUserService interface {
	UploadImage(ctx context.Context, userID string, r io.Reader) (*model.User, error)
	WithAvatarURL(ctx context.Context, user *model.User) (*model.User, error)
}
