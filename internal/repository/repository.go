package repository

import (
	"context"
	"log"
	"server/internal/models"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) CreateUser(ctx context.Context, user models.User) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, "INSERT INTO users (username, password, email) VALUES ($1, $2, $3) RETURNING id", user.Username, user.Password, user.Email).Scan(&id)
	if err != nil {
		logger.Errorf("failed to insert user: %w", err)
		return 0, err
	}

	log.Printf("Created user with id: %d", id)
	return id, nil
}
