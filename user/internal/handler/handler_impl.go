package handler

import (
	"github.com/radik-alt/auth_service/user/internal/service"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

type userHandler struct {
	userv1.UnimplementedUserServiceServer
	service       service.UserService
	avatarService service.AvatarUserService
}

func NewUserHandler(userService service.UserService, avatarService service.AvatarUserService) *userHandler {
	return &userHandler{
		service:       userService,
		avatarService: avatarService,
	}
}
