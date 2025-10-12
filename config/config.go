package config

import (
	"fmt"
	"os"
)

type Config struct {
	GinMode           string
	Host              string
	Port              string
	ProductServiceURL string
	DBType            string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPass            string
	DBName            string
	RedisHost         string
	RedisPort         string
	RabbitMQHost      string
	RabbitMQPort      string
	RabbitMQUser      string
	RabbitMQPass      string
}

func LoadConfig() *Config {
	return &Config{
		GinMode: getEnv("GIN_MODE", "debug"),
		Host:    getEnv("HOST", "0.0.0.0"),
		Port:    getEnv("PORT", "5000"),

		ProductServiceURL: getEnv("PRODUCT_SERVICE_URL", "http://product-service:4000"),

		DBType: getEnv("DATABASE_TYPE", "postgresql"),
		DBHost: getEnv("DATABASE_HOST", "postgres"),
		DBPort: getEnv("DATABASE_PORT", "5432"),
		DBUser: getEnv("DATABASE_USERNAME", "root"),
		DBPass: getEnv("DATABASE_PASSWORD", "rootpass"),
		DBName: getEnv("DATABASE_NAME", "order_db"),

		RedisHost: getEnv("REDIS_HOST", "redis"),
		RedisPort: getEnv("REDIS_PORT", "6379"),

		RabbitMQHost: getEnv("RABBITMQ_HOST", "rabbitmq"),
		RabbitMQPort: getEnv("RABBITMQ_PORT", "5672"),
		RabbitMQUser: getEnv("RABBITMQ_USER", "guest"),
		RabbitMQPass: getEnv("RABBITMQ_PASS", "guest"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (c *Config) GetDBURL() string {
	return fmt.Sprintf(
		"%s://%s:%s@%s:%s/%s",
		c.DBType,
		c.DBUser, c.DBPass,
		c.DBHost, c.DBPort,
		c.DBName,
	)
}

func (c *Config) GetRabbitMQURL() string {
	return fmt.Sprintf(
		"amqp://%s:%s@%s:%s",
		c.RabbitMQUser, c.RabbitMQPass,
		c.RabbitMQHost, c.RabbitMQPort,
	)
}

func (c *Config) GetRedisURL() string {
	return fmt.Sprintf(
		"%s:%s",
		c.RedisHost, c.RedisPort,
	)
}

func (c *Config) GetAppURL() string {
	return fmt.Sprintf(
		"%s:%s",
		c.Host, c.Port,
	)
}
