package user

import (
	"github.com/radik-alt/auth_service/user/internal/repository"
	"github.com/radik-alt/auth_service/user/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	userRepo      repository.UserRepository
	avatarService service.AvatarUserService
	bcryptCost    int
}

func NewUserService(
	userRepo repository.UserRepository,
	avatarService service.AvatarUserService,
) service.UserService {
	return &userService{
		userRepo:      userRepo,
		avatarService: avatarService,
		bcryptCost:    bcrypt.DefaultCost,
	}
}
