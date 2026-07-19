package repository

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
)

func (r *UserRepo) UpdateUserPassword(ctx context.Context, id int, password string) error {
	query := `UPDATE users SET password = $1 WHERE id = $2`
	result, err := r.db.Exec(ctx, query, password, id)
	if err != nil {
		log.Printf("UpdateUserPassword DB Error: %v", err)
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	log.Printf("sucsessfuly changed password for usr: %v", id)
	return nil
}
