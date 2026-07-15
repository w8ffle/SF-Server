package service

import (
	"context"
	"log"
	"server/internal/models"
	"server/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepo
}

func NewUserService(repo *repository.UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (int, error) {
	password, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println(err)
		return 0, err
	}
	user := models.User{
		Username: req.Username,
		Password: string(password),
		Email:    req.Email,
	}
	ID, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return 0, err
	}
	return ID, nil
}
