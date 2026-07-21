package handler

import (
	config "MarketPlace/config"
	"MarketPlace/data/db"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

func GetActiveListingsHandler(c *gin.Context) {
	mongoClient := db.GetMongoClient()
	collection := mongoClient.
		Database(config.App.Mongo.Database).
		Collection("ads")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"count": 0})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}
