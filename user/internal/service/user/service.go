package user

import (
	"context"

	"github.com/radik-alt/auth_service/user/internal/model"
)

type UserRepository interface {
	CreateUser(ctx context.Context, param model.CreateUserParams) (*model.User, error)
	UpdateUser(ctx context.Context, userID string, params model.UpdateUserParams) (*model.User, error)

	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, userID string) (*model.User, error)
}
