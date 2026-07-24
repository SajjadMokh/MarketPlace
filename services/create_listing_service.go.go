package services

import (
	"MarketPlace/data/db"
	"MarketPlace/data/model"
	"MarketPlace/kafka"
	"MarketPlace/logging"
	"fmt"
)

type CreateListingInput struct {
	Title        string
	Price        float64
	CityName     string
	CategoryName string
	Description  string
	ImagePath    string
	Phone        string
	UserID       uint
}

func CreateListing(input CreateListingInput) (*model.Listing, error) {
	logger := logging.GetLogger()
	database := db.GetDb()

	var city model.City
	if err := database.Where("name = ?", input.CityName).First(&city).Error; err != nil {
		logger.Errorw("city not found", "city", input.CityName, "error", err)
		return nil, ErrCityNotFound
	}

	var category model.Category
	if err := database.Where("name = ?", input.CategoryName).First(&category).Error; err != nil {
		logger.Errorw("category not found", "category", input.CategoryName, "error", err)
		return nil, ErrCategoryNotFound
	}

	listing := model.Listing{
		Title:       input.Title,
		Price:       input.Price,
		Description: input.Description,
		ImagePath:   input.ImagePath,
		CityID:      city.ID,
		CategoryID:  category.ID,
		Phone:       input.Phone,
		UserID:      input.UserID,
	}

	if err := database.Create(&listing).Error; err != nil {
		logger.Errorw("failed to create listing", "error", err)
		return nil, fmt.Errorf("%w: %v", ErrListingCreate, err)
	}

	// mongoClient := db.GetMongoClient()
	// collection := mongoClient.
	// 	Database(config.App.Mongo.Database).
	// 	Collection("ads")

	// mongoAd := model.MongoListing{
	// 	ID:          listing.ID,
	// 	Title:       listing.Title,
	// 	Price:       listing.Price,
	// 	Description: listing.Description,
	// 	ImagePath:   listing.ImagePath,
	// 	Phone:       listing.Phone,
	// 	City:        city.Name,
	// 	Category:    category.Name,
	// }

	// ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// defer cancel()

	// if _, err := collection.InsertOne(ctx, mongoAd); err != nil {
	// 	logger.Errorw("failed to insert listing into mongodb", "listing_id", listing.ID, "error", err)
	// }

	event := kafka.ListingCreatedEvent{

		Event: "ListingCreated",

		ListingID: listing.ID,

		Title: listing.Title,

		Price: listing.Price,

		Description: listing.Description,

		ImagePath: listing.ImagePath,

		Phone: listing.Phone,

		City: city.Name,

		Category: category.Name,

		UserID: listing.UserID,
	}

	err := kafka.PublishListingCreated(event)

	if err != nil {

		logger.Errorw(
			"failed to publish listing event",
			"error",
			err,
		)
	}

	logger.Infow("listing created successfully", "listing_id", listing.ID, "user_id", listing.UserID)

	return &listing, nil
}
