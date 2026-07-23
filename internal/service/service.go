package service

import (
	"errors"
	"server/internal/repository"

	"github.com/redis/go-redis/v9"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrWrongPassword = errors.New("missmatched passwords")
)

type UserService struct {
	repo *repository.UserRepo
	rdb  *redis.Client
}

func NewUserService(repo *repository.UserRepo, rdb *redis.Client) *UserService {
	return &UserService{repo: repo, rdb: rdb}
}
