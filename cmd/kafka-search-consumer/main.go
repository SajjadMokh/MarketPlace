package main

import (
	"MarketPlace/config"
	"MarketPlace/data/db"
	"MarketPlace/kafka"
	"MarketPlace/logging"
)

func main() {
	config.Load()

	logging.InitLogger()

	defer logging.Sync()

	err := db.InitMongo()

	if err != nil {

		panic(err)

	}

	kafka.StartSearchConsumer()

}
