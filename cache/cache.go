package cache

import (
	"MarketPlace/data/model"
	"MarketPlace/logging"
	"MarketPlace/pkg/metrics"
	"encoding/json"
	"time"
)


// ذخیره لیست آگهی‌ها در کش
func SetListingsCache(
	key string,
	listings []model.Listing,
	ttl time.Duration,
) error {

	data, err := json.Marshal(listings)

	if err != nil {

		logging.GetLogger().Errorw(
			"failed to marshal listings",
			"error",
			err,
		)

		return err
	}


	return Client.Set(
		ctx,
		key,
		data,
		ttl,
	).Err()
}



// خواندن لیست آگهی‌ها از کش
func GetListingsCache(key string) ([]model.Listing,error) {


	val, err := Client.Get(
		ctx,
		key,
	).Result()


	if err != nil {

		return nil,err
	}


	// Cache Hit
	metrics.CacheHits.Inc()



	var listings []model.Listing


	if err := json.Unmarshal(
		[]byte(val),
		&listings,
	); err != nil {


		logging.GetLogger().Errorw(
			"failed to unmarshal listings",
			"error",
			err,
		)


		return nil,err
	}


	return listings,nil
}
