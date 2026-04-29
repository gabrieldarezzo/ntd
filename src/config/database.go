package config

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectDB reads connection parameters from environment variables and returns
// a fully configured *gorm.DB. Panics on failure so misconfiguration is caught at startup.
//
// Required env vars: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME.
func ConnectDB() *gorm.DB {
	host := requireEnv("DB_HOST")
	port := requireEnv("DB_PORT")
	user := requireEnv("DB_USER")
	password := requireEnv("DB_PASSWORD")
	dbName := requireEnv("DB_NAME")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		host, port, user, password, dbName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect to database: %v", err))
	}

	return db
}

// requireEnv reads an environment variable and panics if it is not set.
func requireEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return val
}
