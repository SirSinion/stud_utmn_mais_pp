package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (g Games) Pending(ctx context.Context) (string, string, error) {
	var id, winner string
	err := g.DB.QueryRow(ctx, "SELECT id,winner FROM games WHERE winner IS NOT NULL AND NOT sent LIMIT 1").Scan(&id, &winner)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", nil
	}
	return id, winner, err
}

func (g Games) MarkSent(ctx context.Context, id string) error {
	_, err := g.DB.Exec(ctx, "UPDATE games SET sent=true WHERE id=$1", id)
	return err
}
