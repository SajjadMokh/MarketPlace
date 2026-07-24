package kafka


import (
	"context"
	"encoding/json"
	"fmt"

	"MarketPlace/logging"

	"github.com/segmentio/kafka-go"
)



func StartNotificationConsumer(){


	reader := kafka.NewReader(kafka.ReaderConfig{

		Brokers: []string{
			"localhost:9092",
		},


		Topic: "listing.created",


		GroupID: "notification-service",

	})


	defer reader.Close()



	logging.GetLogger().Infow(
		"notification consumer started",
	)



	for{


		message, err := reader.ReadMessage(context.Background())


		if err != nil {

			logging.GetLogger().Errorw(
				"failed reading kafka message",
				"error",
				err,
			)

			continue
		}



		var event ListingCreatedEvent


		err = json.Unmarshal(
			message.Value,
			&event,
		)


		if err != nil {

			logging.GetLogger().Errorw(
				"failed decode event",
				"error",
				err,
			)

			continue
		}



		sendNotification(event)


	}

}




func sendNotification(event ListingCreatedEvent){


	fmt.Println(
		"🔔 New Notification:",
		event.Title,
	)


	logging.GetLogger().Infow(
		"notification sent",
		"listing_id",
		event.ListingID,
		"title",
		event.Title,
	)

}