package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"server/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *UserService) GetUser(ctx context.Context, id int) (models.User, error) {
	cacheKey := fmt.Sprintf("user:%d", id)

	cachedData, err := s.rdb.Get(ctx, cacheKey).Bytes()
	if err == nil {
		log.Printf("Cache Hit for user: %d", id)
		var user models.User
		if err := json.Unmarshal(cachedData, &user); err == nil {
			return user, nil
		}
	}

	log.Printf("Cache Miss for user: %d, fetching from DB", id)
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, ErrUserNotFound
		}
		return models.User{}, err
	}

	userData, err := json.Marshal(user)
	if err == nil {
		s.rdb.Set(ctx, cacheKey, userData, 5*time.Minute)
	}

	return user, nil
}
