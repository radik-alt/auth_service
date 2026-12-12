package user

import (
	"golang.org/x/crypto/bcrypt"

	"github.com/radik-alt/auth_service/user/internal/service"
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
