package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"cosmic/api"
	"cosmic/internal/app"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const schema = `
CREATE TABLE IF NOT EXISTS players(id text PRIMARY KEY, name text NOT NULL);
CREATE TABLE IF NOT EXISTS wins(game text PRIMARY KEY, player text REFERENCES players(id));
CREATE INDEX IF NOT EXISTS wins_player ON wins(player);`

type meta struct {
	api.UnimplementedMetaServer
	db    *pgxpool.Pool
	redis *redis.Client
}

func (m *meta) Register(ctx context.Context, in *api.Name) (*api.Session, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 32 {
		return nil, status.Error(codes.InvalidArgument, "name must contain 1–32 characters")
	}
	p := &api.Player{Id: app.ID(), Name: name}
	_, err := m.db.Exec(ctx, "INSERT INTO players VALUES ($1,$2)", p.Id, p.Name)
	if err != nil {
		return nil, err
	}
	token := app.ID()
	err = m.redis.Set(ctx, "session:"+token, p.Id, 24*time.Hour).Err()
	return &api.Session{Player: p, Token: token}, err
}

func (m *meta) Profile(ctx context.Context, in *api.Token) (*api.Player, error) {
	id, err := app.Authenticate(ctx, m.redis, in.Token)
	if err != nil {
		return nil, err
	}
	p := &api.Player{Id: id}
	err = m.db.QueryRow(ctx, `SELECT name,(SELECT count(*) FROM wins WHERE player=$1) FROM players WHERE id=$1`, id).Scan(&p.Name, &p.Wins)
	return p, err
}

func (m *meta) consume() {
	ctx := context.Background()
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{os.Getenv("KAFKA")}, Topic: app.Topic, GroupID: "meta"})
	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			log.Print(err)
			time.Sleep(time.Second)
			continue
		}
		for {
			_, err = m.db.Exec(ctx, "INSERT INTO wins VALUES ($1,$2) ON CONFLICT DO NOTHING", string(msg.Key), string(msg.Value))
			if err == nil {
				break
			}
			log.Print(err)
			time.Sleep(time.Second)
		}
		if err = r.CommitMessages(ctx, msg); err != nil {
			log.Print(err)
		}
	}
}
func main() {
	m := &meta{db: app.DB(schema), redis: app.Redis()}
	go m.consume()
	s := grpc.NewServer()
	api.RegisterMetaServer(s, m)
	app.Serve(s)
}
