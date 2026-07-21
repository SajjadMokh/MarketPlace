package services

import (
	config "MarketPlace/config"
	"MarketPlace/data/db"
	"MarketPlace/data/model"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type SearchListingResult struct {
	Title       string `json:"Title"`
	Description string `json:"Description"`
	Price       any    `json:"Price"`
	ImagePath   string `json:"ImagePath"`
	Phone       string `json:"Phone"`
	City        struct {
		Name string `json:"Name"`
	} `json:"City"`
	Category struct {
		Name string `json:"Name"`
	} `json:"Category"`
}

func SearchListings(cityQuery, categoryQuery string) ([]SearchListingResult, error) {
	mongoClient := db.GetMongoClient()
	collection := mongoClient.
		Database(config.App.Mongo.Database).
		Collection("ads")

	filter := bson.M{}
	if cityQuery != "" {
		filter["city"] = bson.M{"$regex": cityQuery, "$options": "i"}
	}
	if categoryQuery != "" {
		filter["category"] = bson.M{"$regex": categoryQuery, "$options": "i"}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var mongoResults []model.MongoListing
	if err := cursor.All(ctx, &mongoResults); err != nil {
		return nil, err
	}

	results := make([]SearchListingResult, 0, len(mongoResults))
	for _, l := range mongoResults {
		var item SearchListingResult
		item.Title = l.Title
		item.Description = l.Description
		item.Price = l.Price
		item.ImagePath = l.ImagePath
		item.Phone = l.Phone
		item.City.Name = l.City
		item.Category.Name = l.Category
		results = append(results, item)
	}

	return results, nil
}
