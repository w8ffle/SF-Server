package service

import (
	"errors"
	"server/internal/repository"
)

var ErrUserNotFound = errors.New("user not found")
var ErrWrongPassword = errors.New("missmatched passwords")

type UserService struct {
	repo *repository.UserRepo
}
