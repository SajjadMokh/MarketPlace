package services

import (
	"MarketPlace/cache"
	"MarketPlace/data/db"
	"MarketPlace/data/model"
	"MarketPlace/logging"
	"fmt"
	"time"
)




func GetCity() ([]model.City, error) {
	var city []model.City

	database := db.GetDb()
	if err := database.Find(&city).Error; err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDataFetch, err)
	}

	return city, nil
}


func GetCategories() ([]model.Category, error) {
	var categories []model.Category

	database := db.GetDb()
	if err := database.Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDataFetch, err)
	}

	return categories, nil
}







const allListingsCacheKey = "ads:all"

func GetAllListings() ([]model.Listing, error) {
	logger := logging.GetLogger()

	// 1) try cache
	listings, err := cache.GetListingsCache(allListingsCacheKey)
	if err == nil {
		logger.Infow("listings returned from redis cache", "key", allListingsCacheKey)
		return listings, nil
	}

	logger.Infow("redis cache miss, falling back to database", "key", allListingsCacheKey)

	// 2) fallback to DB
	var freshListings []model.Listing
	database := db.GetDb().Preload("City").Preload("Category")

	if err := database.Find(&freshListings).Error; err != nil {
		logger.Errorw("failed to fetch listings from database", "error", err)
		return nil, fmt.Errorf("%w: %v", ErrDataFetch, err)
	}

	logger.Infow("listings fetched successfully from database", "count", len(freshListings))

	// 3) set cache (best effort)
	if err := cache.SetListingsCache(allListingsCacheKey, freshListings, time.Minute); err != nil {
		logger.Errorw("failed to store listings in redis cache", "key", allListingsCacheKey, "error", err)
	} else {
		logger.Infow("listings cached successfully", "key", allListingsCacheKey, "ttl", "60s")
	}

	return freshListings, nil
}
