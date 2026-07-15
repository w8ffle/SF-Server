package repository

import (
	"context"
	"errors"
	"log"
	"server/internal/models"

	"github.com/jackc/pgx/v5"
)

func (r *UserRepo) GetUserByID(ctx context.Context, id int) (models.User, error) {
	var user models.User
	query := "SELECT id, username, password, email FROM users WHERE id = $1"

	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.Email)
	errors.Is(err, pgx.ErrNoRows)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, err
		}

		log.Printf("GetUserByID DB Scan Error: %v", err)
		return models.User{}, err
	}
	return user, nil
}
