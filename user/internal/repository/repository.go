package repository

import (
	"context"

	"github.com/radik-alt/auth_service/user/internal/model"
)

type UserRepository interface {
	CreateUser(ctx context.Context, param model.CreateUserParams) (*model.User, error)
	UpdateUser(ctx context.Context, userID string, params model.UpdateUserParams) (*model.User, error)

	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByUserId(ctx context.Context, userId string) (*model.User, error)
	SetHasAvatar(ctx context.Context, userID string, hasAvatar bool) (*model.User, error)
}
