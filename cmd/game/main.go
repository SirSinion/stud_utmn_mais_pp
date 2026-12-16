package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"cosmic/api"
	"cosmic/internal/app"
	"cosmic/internal/game"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const schema = `
CREATE TABLE IF NOT EXISTS games(id text PRIMARY KEY, state jsonb NOT NULL,
 winner text, sent boolean DEFAULT false);
CREATE INDEX IF NOT EXISTS pending ON games(id) WHERE winner IS NOT NULL AND NOT sent;`

type server struct {
	api.UnimplementedGameServer
	db    *pgxpool.Pool
	redis *redis.Client
	lobby api.LobbyClient
}

func (g *server) Create(ctx context.Context, r *api.Room) (*api.State, error) {
	if len(r.Players) < 2 || len(r.Players) > 4 {
		return nil, status.Error(codes.InvalidArgument, "need 2–4 players")
	}
	_, err := g.db.Exec(ctx, "INSERT INTO games(id,state) VALUES($1,$2) ON CONFLICT DO NOTHING", r.Id, game.New(r))
	if err != nil {
		return nil, err
	}
	return g.Get(ctx, &api.Request{Id: r.Id, Player: r.Players[0]})
}

func load(row pgx.Row, player string) (*api.State, error) {
	s := new(api.State)
	err := row.Scan(s)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "game not found")
	}
	if err != nil {
		return nil, err
	}
	for _, ship := range s.Ships {
		if ship.Player == player {
			return s, nil
		}
	}
	return nil, status.Error(codes.PermissionDenied, "players only")
}

func (g *server) Get(ctx context.Context, in *api.Request) (*api.State, error) {
	return load(g.db.QueryRow(ctx, "SELECT state FROM games WHERE id=$1", in.Id), in.Player)
}

func (g *server) Move(ctx context.Context, in *api.Request) (*api.State, error) {
	tx, err := g.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	s, err := load(tx.QueryRow(ctx, "SELECT state FROM games WHERE id=$1 FOR UPDATE", in.Id), in.Player)
	if err != nil {
		return nil, err
	}
	if err = game.Move(s, in.Player, in.Action); err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, "UPDATE games SET state=$2,winner=NULLIF($3,'') WHERE id=$1", in.Id, s, s.Winner)
	if err != nil {
		return nil, err
	}
	return s, tx.Commit(ctx)
}

// Unsent results survive restarts. Meta deduplicates by game ID.
func (g *server) publish() {
	w := &kafka.Writer{Addr: kafka.TCP(os.Getenv("KAFKA")), Topic: app.Topic, AllowAutoTopicCreation: true, RequiredAcks: kafka.RequireAll}
	for range time.Tick(time.Second) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		var id, winner string
		err := g.db.QueryRow(ctx, "SELECT id,winner FROM games WHERE winner IS NOT NULL AND NOT sent LIMIT 1").Scan(&id, &winner)
		if err == nil {
			err = w.WriteMessages(ctx, kafka.Message{Key: []byte(id), Value: []byte(winner)})
		}
		if err == nil {
			_, err = g.lobby.Close(ctx, &api.Request{Id: id})
		}
		if err == nil {
			_, err = g.db.Exec(ctx, "UPDATE games SET sent=true WHERE id=$1", id)
		}
		cancel()
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Print(err)
		}
	}
}

func main() {
	g := &server{db: app.DB(schema), redis: app.Redis(), lobby: api.NewLobbyClient(app.Dial("LOBBY"))}
	go g.publish()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws/{id}", g.socket)
	go func() {
		log.Fatal((&http.Server{Addr: ":8081", Handler: mux, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe())
	}()
	s := grpc.NewServer()
	api.RegisterGameServer(s, g)
	app.Serve(s)
}
