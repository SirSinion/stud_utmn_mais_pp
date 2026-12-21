package consumer

import (
	"context"
	"log"
	"time"

	"cosmic/internal/app"

	"github.com/segmentio/kafka-go"
)

type RecordWin func(context.Context, string, string) error

func Run(broker string, record RecordWin) {
	ctx := context.Background()
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{broker}, Topic: app.Topic, GroupID: "meta"})
	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			log.Print(err)
			time.Sleep(time.Second)
			continue
		}
		for {
			err = record(ctx, string(msg.Key), string(msg.Value))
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
