package kafka

import (
	"MarketPlace/config"
	"MarketPlace/data/db"
	"MarketPlace/data/model"
	"MarketPlace/logging"
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
)

func StartSearchConsumer() {

	reader := kafka.NewReader(kafka.ReaderConfig{

		Brokers: []string{
			"localhost:9092",
		},

		Topic: "listing.created",

		GroupID: "search-service",
	})

	defer reader.Close()

	logger := logging.GetLogger()

	logger.Infow(
		"search consumer started",
	)

	mongoClient := db.GetMongoClient()

	collection := mongoClient.
		Database(config.App.Mongo.Database).
		Collection("ads")

	for {

		message, err := reader.ReadMessage(context.Background())

		if err != nil {

			logger.Errorw(
				"kafka read error",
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

			logger.Errorw(
				"event decode failed",
				"error",
				err,
			)

			continue
		}

		mongoAd := model.MongoListing{

			ID: event.ListingID,

			Title: event.Title,

			Price: event.Price,

			Description: event.Description,

			ImagePath: event.ImagePath,

			Phone: event.Phone,

			City: event.City,

			Category: event.Category,
		}

		_, err = collection.InsertOne(
			context.Background(),
			mongoAd,
		)

		if err != nil {

			logger.Errorw(
				"mongodb insert failed",
				"error",
				err,
			)

			continue
		}

		fmt.Println(
			"Mongo updated:",
			event.Title,
		)

		logger.Infow(
			"listing added to search database",
			"listing_id",
			event.ListingID,
		)

	}

}
