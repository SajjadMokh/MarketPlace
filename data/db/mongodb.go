package db

import (
	config "MarketPlace/config"
	"MarketPlace/logging"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)


var MongoClient *mongo.Client


func InitMongo() error {


	cfg := config.App.Mongo


	uri := fmt.Sprintf(
		"mongodb://%s:%s@%s:%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
	)


	clientOptions := options.Client().
		ApplyURI(uri).
		SetMonitor(logging.NewMongoMonitor(logging.GetLogger()))



	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()



	client, err := mongo.Connect(ctx, clientOptions)

	if err != nil {

		logging.GetLogger().Errorw(
			"failed to connect to MongoDB",
			"error",err,
		)

		return err
	}



	if err := client.Ping(ctx,nil); err != nil {

		logging.GetLogger().Errorw(
			"MongoDB ping failed",
			"error",err,
		)

		return err
	}



	logging.GetLogger().Infow(
		"connected to MongoDB successfully",
		"host",cfg.Host,
		"port",cfg.Port,
		"database",cfg.Database,
	)



	MongoClient = client


	return nil
}



func GetMongoClient() *mongo.Client {
	return MongoClient
}