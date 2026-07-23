package repository

import (
	"context"
	"fmt"
	"log"
	"server/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) CreateUser(ctx context.Context, user models.User) (int, error) {
	var id int
	query := "INSERT INTO users (username, password, email) VALUES ($1, $2, $3) RETURNING id"
	err := r.db.QueryRow(ctx, query,
		user.Username, // $1
		user.Password, // $2
		user.Email,    // $3
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to insert user: %w", err)
	}

	log.Printf("Created user with id: %d", id)
	return id, nil
}
