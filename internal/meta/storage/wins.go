package storage

import (
	"context"

	"cosmic/internal/meta/domain"
)

func (p Players) RecordWin(ctx context.Context, game, winner string) error {
	_, err := p.DB.Exec(ctx, "INSERT INTO wins(game,player) VALUES ($1,$2) ON CONFLICT DO NOTHING", game, winner)
	return err
}

func (p Players) Top(ctx context.Context, limit int) ([]*domain.Player, error) {
	rows, err := p.DB.Query(ctx, `SELECT p.id,p.name,count(*) AS total
 FROM players p JOIN wins w ON w.player=p.id
 GROUP BY p.id ORDER BY total DESC,p.name,p.id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var players []*domain.Player
	for rows.Next() {
		player := new(domain.Player)
		if err := rows.Scan(&player.ID, &player.Name, &player.Wins); err != nil {
			return nil, err
		}
		players = append(players, player)
	}
	return players, rows.Err()
}
