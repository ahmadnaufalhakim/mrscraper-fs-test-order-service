package main

import (
	"fmt"
	"log"

	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/config"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/events"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/handlers"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/repository"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/services"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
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
	// Auto Migrate
	db.AutoMigrate(&models.Order{})

	// Initialize Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.GetRedisURL(),
	})

	// Initialize RabbitMQ connection
	rabbitMQ, err := events.NewRabbitMQ(cfg.GetRabbitMQURL())
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ: ", err)
	}
	defer rabbitMQ.Close()

	// Initialize repository, service, and handler
	orderRepo := repository.NewOrderRepository(db, rdb)
	productRepo := repository.NewProductRepository(cfg.ProductServiceURL)
	orderService := services.NewOrderService(orderRepo, productRepo, rabbitMQ)
	orderHandler := handlers.NewOrderHandler(orderService)

	// Setup Gin router
	gin.SetMode(cfg.GinMode)
	r := gin.Default()

	// Setup routes
	r.POST("/orders", orderHandler.CreateOrder)
	r.GET("/orders/product/:productId", orderHandler.GetOrdersByProductID)

	// Start Gin server
	r.Run(cfg.GetAppURL())
}
