package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const Topic = "game-finished"

func ID() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

func Redis() *redis.Client { return redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS")}) }

func Authenticate(ctx context.Context, r *redis.Client, token string) (string, error) {
	id, err := r.Get(ctx, "session:"+token).Result()
	if err == redis.Nil {
		return "", status.Error(codes.Unauthenticated, "invalid session")
	}
	return id, err
}

func DB(schema string) *pgxpool.Pool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if _, err = db.Exec(ctx, schema); err != nil {
		log.Fatal(err)
	}
	return db
}

func Dial(key string) *grpc.ClientConn {
	conn, err := grpc.NewClient(os.Getenv(key), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	return conn
}

func Serve(server *grpc.Server) {
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(server.Serve(listener))
}
