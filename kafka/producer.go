package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
)

func PublishListingCreated(event ListingCreatedEvent) error {

	writer := kafka.NewWriter(kafka.WriterConfig{

		Brokers: []string{"localhost:9092"},

		Topic: "listing.created",
	})

	defer writer.Close()

	data, err := json.Marshal(event)

	if err != nil {
		return err
	}

	err = writer.WriteMessages(
		context.Background(),

		kafka.Message{

			Key: []byte(
				fmt.Sprintf("%d", event.ListingID),
			),

			Value: data,
		},
	)

	return err
}
