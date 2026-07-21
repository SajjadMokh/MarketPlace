package main

import (
	"MarketPlace/api/router"
	"MarketPlace/cache"
	config "MarketPlace/config"
	"MarketPlace/data/db"
	"MarketPlace/data/db/migration"
	"MarketPlace/logging" // اضافه شد: پکیج لاگر خودمون
	"MarketPlace/pkg/metrics"
	"MarketPlace/services"
	"fmt"
)

func main() {

	config.Load()

	// 🚀 راه‌اندازی Logger
	logging.InitLogger()
	defer logging.Sync()

	log := logging.GetLogger()
	log.Infow("application starting")

	if err := db.InitDb(); err != nil {
		log.Fatalf("❌ failed to connect to database: %v", err)
	}

	// مهاجرت و داده‌های پیش‌فرض
	migration.Up_1()

	// راه‌اندازی Redis
	cache.InitRedis()

	// بار گذاری کلید ها برای  استفاده در امضا  توکن
	services.InitJWTKeys(
		config.App.JWT.PrivateKey,
		config.App.JWT.PublicKey,
	)
	// ثبت متریک‌ها
	metrics.RegisterAll()

	// اتصال به MongoDB
	if err := db.InitMongo(); err != nil {
		log.Fatalf("❌ failed to connect to MongoDB: %v", err)
	}

	// ثبت مسیرها
	r := router.SetupRoutes()

	addr := fmt.Sprintf("%s:%s", config.App.App.Host, config.App.App.Port)

	log.Infow("server started", "address", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
