package publisher

import (
	"context"
	"log"
	"time"

	"cosmic/api"
	"cosmic/internal/app"

	"github.com/segmentio/kafka-go"
)

type Results interface {
	Pending(context.Context) (string, string, error)
	MarkSent(context.Context, string) error
}

// Meta deduplicates results by game ID if delivery is retried.
func Run(broker string, results Results, lobby api.LobbyClient) {
	w := &kafka.Writer{Addr: kafka.TCP(broker), Topic: app.Topic, AllowAutoTopicCreation: true, RequiredAcks: kafka.RequireAll}
	for range time.Tick(time.Second) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := publish(ctx, w, results, lobby)
		cancel()
		if err != nil {
			log.Print(err)
		}
	}
}

func publish(ctx context.Context, w *kafka.Writer, results Results, lobby api.LobbyClient) error {
	id, winner, err := results.Pending(ctx)
	if err != nil || id == "" {
		return err
	}
	if err = w.WriteMessages(ctx, kafka.Message{Key: []byte(id), Value: []byte(winner)}); err != nil {
		return err
	}
	if _, err = lobby.Close(ctx, &api.Request{Id: id}); err != nil {
		return err
	}
	return results.MarkSent(ctx, id)
}
