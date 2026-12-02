package handler

import (
	"net/mail"
	"regexp"
	"unicode/utf8"
)

const (
	minPasswordLen = 8
	maxPasswordLen = 72
	maxEmailLen    = 254
	maxBioLen      = 500
)

var (
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_.]{3,32}$`)
	phoneRe    = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`) // E.164
	uuidRe     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// validateUserID нужен до похода в БД: невалидный UUID Postgres вернёт как ошибку запроса (Internal), а не NotFound
func validateUserID(userID string) error {
	if userID == "" {
		return requiredField("user_id")
	}
	if !uuidRe.MatchString(userID) {
		return invalidField("user_id", "must be a UUID")
	}
	return nil
}

func validateBio(bio string) error {
	if utf8.RuneCountInString(bio) > maxBioLen {
		return invalidField("bio", "must be at most 500 characters")
	}
	return nil
}

func validateEmail(email string) error {
	if email == "" {
		return requiredField("email")
	}
	if len(email) > maxEmailLen {
		return invalidField("email", "too long")
	}

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return invalidField("email", "invalid format")
	}
	return nil
}

func validateUsername(username string) error {
	if username == "" {
		return requiredField("username")
	}
	if !usernameRe.MatchString(username) {
		return invalidField("username", "must be 3-32 characters: letters, digits, '_' or '.'")
	}
	return nil
}

func validatePassword(password string) error {
	if password == "" {
		return requiredField("password")
	}
	if len(password) < minPasswordLen {
		return invalidField("password", "must be at least 8 characters")
	}
	if len(password) > maxPasswordLen {
		return invalidField("password", "must be at most 72 bytes")
	}
	return nil
}

func validatePhone(phone *string) error {
	if phone == nil {
		return nil
	}
	if !phoneRe.MatchString(*phone) {
		return invalidField("phone", "must be in E.164 format, e.g. +79991234567")
	}
	return nil
}
