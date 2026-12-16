package storage

import (
	"context"
	"cosmic/api"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const Schema = `
CREATE TABLE IF NOT EXISTS games(id text PRIMARY KEY, state jsonb NOT NULL,
 winner text, sent boolean DEFAULT false);
CREATE INDEX IF NOT EXISTS pending ON games(id) WHERE winner IS NOT NULL AND NOT sent;
CREATE TABLE IF NOT EXISTS turns(
 game text REFERENCES games(id), number integer, entry jsonb NOT NULL,
 PRIMARY KEY(game,number));`

type Games struct{ DB *pgxpool.Pool }

func (g Games) Create(ctx context.Context, state *api.State) error {
	_, err := g.DB.Exec(ctx, "INSERT INTO games(id,state) VALUES($1,$2) ON CONFLICT DO NOTHING", state.Id, state)
	return err
}
func load(row pgx.Row) (*api.State, error) {
	state := new(api.State)
	err := row.Scan(state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "game not found")
	}
	return state, err
}

func (g Games) Get(ctx context.Context, id string) (*api.State, error) {
	return load(g.DB.QueryRow(ctx, "SELECT state FROM games WHERE id=$1", id))
}
