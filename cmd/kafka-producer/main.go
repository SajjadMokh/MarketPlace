package main

import "MarketPlace/kafka"

func main() {

	event := kafka.ListingCreatedEvent{

		Event: "ListingCreated",

		ListingID: 1,

		Title: "test phone",

		Price: 500,

		City: "Tehran",

		Category: "Mobile",
	}

	err := kafka.PublishListingCreated(event)

	if err != nil {

		panic(err)

	}

}
