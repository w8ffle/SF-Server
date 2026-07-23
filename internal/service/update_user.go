package service

import (
	"context"
	"errors"
	"log"
	"server/internal/models"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) UpdateUser(ctx context.Context, id int, req models.UpdateUserRequest) error {
	_, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println(err)
		return err
	}

	err = s.repo.UpdateUserPassword(ctx, id, string(hashedPassword))
	if err != nil {
		return err
	}

	return nil
}
