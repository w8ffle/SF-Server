package service

import (
	"context"
	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) DeleteUser(ctx context.Context, id int, password string) error {
	user, err := s.GetUser(ctx, id)
	if err != nil {
		return ErrUserNotFound
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return bcrypt.ErrMismatchedHashAndPassword
	}
	err = s.repo.DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
