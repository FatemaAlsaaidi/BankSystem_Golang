package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	log.Println("database.Connect() was executed")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	if host == "" || dbName == "" {
		log.Fatalf(" Missing DB environment variables (DB_HOST or DB_NAME)")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Muscat",
		host, user, password, dbName, port,
	)

	var db *gorm.DB
	var err error

	for i := 1; i <= 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("Database connected successfully")
			DB = db
			return
		}

		log.Printf("Waiting for DB... attempt %d/10: %v", i, err)
		time.Sleep(3 * time.Second)
	}

	log.Fatalf("Failed to connect to database after 10 tries: %v", err)
}
