package repository

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)

func (r *UserRepo) DeleteUser(ctx context.Context, id int) error {
	query := "DELETE FROM users WHERE id = $1"
	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	log.Printf("Sucsesfully deleted usr by id: %v ", id)
	return nil
}
