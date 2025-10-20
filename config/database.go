package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func SetupDatabaseConnection() *gorm.DB {
	errEnv := godotenv.Load()

	if errEnv != nil {
		panic("Failed to load env file")
	}
	var dbHost string = os.Getenv("DB_HOST")
	var dbUser string = os.Getenv("DB_USERNAME")
	var dbPass string = os.Getenv("DB_PASSWORD")
	var dbName string = os.Getenv("DB_DATABASE")
	var dbPort string = os.Getenv("DB_PORT")
	dbQueryTimeout := os.Getenv("DB_QUERY_TIMEOUT")
	if dbQueryTimeout == "" {
		dbQueryTimeout = "300000" // 300 seconds or 5 mins
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable statement_timeout=%s TimeZone=Asia/Jakarta", dbHost, dbUser, dbPass, dbName, dbPort, dbQueryTimeout)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Failed to create a connection database")
	}

	sqlDB, _ := db.DB()
	sqlDB.SetConnMaxIdleTime(time.Second * 5)
	sqlDB.SetConnMaxLifetime(time.Minute * 5)
	sqlDB.SetMaxIdleConns(10)  // SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
	sqlDB.SetMaxOpenConns(100) // SetMaxOpenConns sets the maximum number of open connections to the database.

	return db
}

func CloseDatabaseConnection(db *gorm.DB) {
	dbSQL, err := db.DB()
	if err != nil {
		panic("Failed to close connection from database")
	}
	dbSQL.Close()
}
