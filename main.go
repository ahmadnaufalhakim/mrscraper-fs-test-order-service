package main

import (
	"fmt"
	"log"

	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/config"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	cfg := config.LoadConfig()
	fmt.Println(cfg.GetDBURL())
	fmt.Println(cfg.GetRabbitMQURL())
	fmt.Println(cfg.GetRedisURL())
}
