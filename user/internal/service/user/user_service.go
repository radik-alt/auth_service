package user

import (
	"github.com/radik-alt/auth_service/user/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	userRepo      UserRepository
	avatarService service.AvatarService
	bcryptCost    int
}

func NewUserService(
	userRepo UserRepository,
	avatarService service.AvatarService,
) service.UserService {
	return &userService{
		userRepo:      userRepo,
		avatarService: avatarService,
		bcryptCost:    bcrypt.DefaultCost,
	}
}
