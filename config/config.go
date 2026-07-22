package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Postgres PostgresConfig
	Mongo    MongoConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Logger   LoggerConfig
}

type AppConfig struct {
	Host string
	Port string
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type MongoConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type JWTConfig struct {
	PrivateKey string
	PublicKey  string
}
type LoggerConfig struct {
	ServiceName string
	Version     string
	Environment string
	Level       string
}

var App Config

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	db, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))

	App = Config{
		App: AppConfig{
			Host: getEnv("APP_HOST", "0.0.0.0"),
			Port: getEnv("APP_PORT", "8080"),
		},

		Postgres: PostgresConfig{
			Host:     getEnv("POSTGRES_HOST", "127.0.0.1"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     getEnv("POSTGRES_USER", "postgres"),
			Password: getEnv("POSTGRES_PASSWORD", ""),
			DBName:   getEnv("POSTGRES_DB", ""),
			SSLMode:  getEnv("POSTGRES_SSLMODE", "disable"),
		},

		Mongo: MongoConfig{
			Host:     getEnv("MONGO_HOST", "127.0.0.1"),
			Port:     getEnv("MONGO_PORT", "27018"),
			User:     getEnv("MONGO_USER", ""),
			Password: getEnv("MONGO_PASSWORD", ""),
			Database: getEnv("MONGO_DATABASE", "MarketplaceSearch"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "127.0.0.1"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       db,
		},

		JWT: JWTConfig{
			PrivateKey: getEnv("JWT_PRIVATE_KEY", "keys/private.pem"),
			PublicKey:  getEnv("JWT_PUBLIC_KEY", "keys/public.pem"),
		},
		Logger: LoggerConfig{
			ServiceName: getEnv("SERVICE_NAME", "marketplace-api"),
			Version:     getEnv("SERVICE_VERSION", "1.0.0"),
			Environment: getEnv("APP_ENV", "development"),
			Level:       getEnv("LOG_LEVEL", "debug"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
