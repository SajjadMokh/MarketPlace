package db

import (
	config "MarketPlace/config"
	"MarketPlace/logging"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDb() error {

	cfg := config.App.Postgres

	dsn := "host=" + cfg.Host +
		" user=" + cfg.User +
		" password=" + cfg.Password +
		" dbname=" + cfg.DBName +
		" port=" + cfg.Port +
		" sslmode=" + cfg.SSLMode


	gormLogger := logging.NewGormZapLogger(
		logging.GetLogger(),
		200*time.Millisecond,
	)


	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})

	if err != nil {
		logging.GetLogger().Errorw(
			"failed to connect to database",
			"error", err,
		)
		return err
	}


	sqlDB, err := db.DB()

	if err != nil {

		logging.GetLogger().Errorw(
			"failed to get database instance for pool configuration",
			"error", err,
		)

		return err
	}


	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(1 * time.Hour)



	logging.GetLogger().Infow(
		"connected to database successfully and connection pool configured",
		"host", cfg.Host,
		"database", cfg.DBName,
		"port", cfg.Port,
		"pool_max_open_connections",100,
		"pool_max_idle_connections",25,
	)


	DB = db

	return nil
}


func GetDb() *gorm.DB {
	return DB
}