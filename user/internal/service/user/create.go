package user

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/radik-alt/auth_service/user/internal/model"
)

func (service *userService) CreateUser(ctx context.Context, input model.CreateUserInput) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), service.bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := service.userRepo.CreateUser(ctx, model.CreateUserParams{
		Email:        strings.ToLower(input.Email),
		Username:     input.Username,
		Phone:        input.Phone,
		PasswordHash: string(hash),
	})
	if err != nil {
		return nil, err
	}

	return user, nil
}
