package storage

import (
	"context"
	"cosmic/api"
	"slices"
)

func (g Games) Update(ctx context.Context, id string, apply func(*api.State) (*api.Turn, error)) (*api.State, error) {
	tx, err := g.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	state, err := load(tx.QueryRow(ctx, "SELECT state FROM games WHERE id=$1 FOR UPDATE", id))
	if err != nil {
		return nil, err
	}
	turn, err := apply(state)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, "UPDATE games SET state=$2,winner=NULLIF($3,'') WHERE id=$1", id, state, state.Winner)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, "INSERT INTO turns(game,number,entry) VALUES($1,$2,$3)", id, turn.Number, turn)
	if err != nil {
		return nil, err
	}
	return state, tx.Commit(ctx)
}

func (g Games) History(ctx context.Context, id string) ([]*api.Turn, error) {
	rows, err := g.DB.Query(ctx, "SELECT entry FROM turns WHERE game=$1 ORDER BY number DESC LIMIT 100", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var turns []*api.Turn
	for rows.Next() {
		entry := new(api.Turn)
		if err := rows.Scan(entry); err != nil {
			return nil, err
		}
		turns = append(turns, entry)
	}
	slices.Reverse(turns)
	return turns, rows.Err()
}
