package storage

import (
	"context"
	"cosmic/api"
	"github.com/jackc/pgx/v5/pgxpool"
)

const Schema = `
CREATE TABLE IF NOT EXISTS players(id text PRIMARY KEY, name text NOT NULL);
CREATE TABLE IF NOT EXISTS wins(game text PRIMARY KEY, player text REFERENCES players(id));
CREATE INDEX IF NOT EXISTS wins_player ON wins(player);`

type Players struct{ DB *pgxpool.Pool }

func (p Players) Add(ctx context.Context, player *api.Player) error {
	_, err := p.DB.Exec(ctx, "INSERT INTO players(id,name) VALUES ($1,$2)", player.Id, player.Name)
	return err
}
func (p Players) Get(ctx context.Context, id string) (*api.Player, error) {
	player := &api.Player{Id: id}
	err := p.DB.QueryRow(ctx, `SELECT name,(SELECT count(*) FROM wins WHERE player=$1) FROM players WHERE id=$1`, id).Scan(&player.Name, &player.Wins)
	return player, err
}
