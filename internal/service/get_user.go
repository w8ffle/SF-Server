package service

import (
	"context"
	"errors"
	"server/internal/models"

	"github.com/jackc/pgx/v5"
)

func (s *UserService) GetUser(ctx context.Context, id int) (models.User, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, ErrUserNotFound
		}
		return models.User{}, err
	}

	return user, nil
}
