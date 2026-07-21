package db

import (
	config "MarketPlace/config"
	"MarketPlace/logging"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDb() error {
	cfg := config.App.Postgres

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Host,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.Port,
		cfg.SSLMode,
	)
	gormLogger := logging.NewGormZapLogger(
		logging.GetLogger(),
		200*time.Millisecond,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		logging.GetLogger().Errorw("failed to connect to database", "error", err)
		return err
	}

	// -------------------------------------------------------------
	// اعمال تنظیمات Connection Pool
	// -------------------------------------------------------------
	sqlDB, err := db.DB()
	if err != nil {
		logging.GetLogger().Errorw("failed to get database instance for pool configuration", "error", err)
		return err
	}

	// سقف اتصالات باز همزمان (جلوی کرش دیتابیس در ترافیک بالا را می‌گیرد)
	sqlDB.SetMaxOpenConns(100)

	// تعداد اتصالاتی که همیشه آماده‌باش در رم می‌مانند
	sqlDB.SetMaxIdleConns(25)

	// بستن اتصال‌های بلااستفاده بعد از ۵ دقیقه برای آزاد کردن منابع
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	// حداکثر طول عمر یک اتصال (جلوگیری از نشت حافظه دیتابیس)
	sqlDB.SetConnMaxLifetime(1 * time.Hour)
	// -------------------------------------------------------------

	logging.GetLogger().Infow("connected to database successfully and connection pool configured", "dsn", dsn)

	DB = db
	return nil
}

func GetDb() *gorm.DB {
	return DB
}
