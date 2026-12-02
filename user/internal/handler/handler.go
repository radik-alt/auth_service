package handler

import (
	"github.com/radik-alt/auth_service/user/internal/service"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

type userHandler struct {
	userv1.UnimplementedUserServiceServer
	userService   service.UserService
	avatarService service.AvatarService
}

func NewUserHandler(userService service.UserService, avatarService service.AvatarService) *userHandler {
	return &userHandler{
		userService:   userService,
		avatarService: avatarService,
	}
}
