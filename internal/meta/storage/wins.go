package storage

import (
	"context"
	"cosmic/api"
)

func (p Players) RecordWin(ctx context.Context, game, winner string) error {
	_, err := p.DB.Exec(ctx, "INSERT INTO wins(game,player) VALUES ($1,$2) ON CONFLICT DO NOTHING", game, winner)
	return err
}

func (p Players) Top(ctx context.Context, limit int) ([]*api.Player, error) {
	rows, err := p.DB.Query(ctx, `SELECT p.id,p.name,count(*) AS total
 FROM players p JOIN wins w ON w.player=p.id
 GROUP BY p.id ORDER BY total DESC,p.name,p.id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var players []*api.Player
	for rows.Next() {
		player := new(api.Player)
		if err := rows.Scan(&player.Id, &player.Name, &player.Wins); err != nil {
			return nil, err
		}
		players = append(players, player)
	}
	return players, rows.Err()
}
