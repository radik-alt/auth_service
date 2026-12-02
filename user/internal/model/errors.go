package model

import "errors"

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrEmailTaken    = errors.New("email already taken")
	ErrUsernameTaken = errors.New("username already taken")
	ErrPhoneTaken    = errors.New("phone already taken")

	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserBlocked        = errors.New("user is blocked")

	ErrAvatarEmpty         = errors.New("avatar is empty")
	ErrAvatarTooLarge      = errors.New("too large avatar")
	ErrAvatarInvalidType   = errors.New("invalid avatar type")
	ErrAvatarBadDimensions = errors.New("avatar dimensions are too large")
)
