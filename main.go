package main

import (
	"fmt"
	"log"

	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/config"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/events"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	// Load environment configuration
	cfg := config.LoadConfig()
	fmt.Println(cfg.GetDBURL())
	fmt.Println(cfg.GetRabbitMQURL())
	fmt.Println(cfg.GetRedisURL())

	// Initialize DB connection
	db, err := gorm.Open(postgres.Open(cfg.GetDBURL()))
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL: ", err)
	}
	fmt.Printf("%+v\n", db)

	// Initialize RabbitMQ connection
	rabbitMQ, err := events.NewRabbitMQ(cfg.GetRabbitMQURL())
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ: ", err)
	}
	defer rabbitMQ.Close()

	fmt.Printf("%+v\n", rabbitMQ)
}
