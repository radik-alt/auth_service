package service

import (
	"context"
	"errors"
	"io"

	"github.com/radik-alt/auth_service/user/internal/model"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrEmailTaken    = errors.New("email already taken")
	ErrUsernameTaken = errors.New("username already taken")
	ErrPhoneTaken    = errors.New("phone already taken")

	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserBlocked        = errors.New("user is blocked")

	ErrAvatarEmpty       = errors.New("avatar is empty")
	ErrTooLargeAvatar    = errors.New("too large avatar")
	ErrAvatarInvalidType = errors.New("invalid avatar type")
	ErrAvatarLargeSize   = errors.New("large avatar size")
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
