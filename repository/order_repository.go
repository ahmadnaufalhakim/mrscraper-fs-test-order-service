package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

type OrderRepository interface {
	Create(order *models.Order) error
	GetByProductID(productID uint) ([]models.Order, error)
}

type orderRepository struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewOrderRepository(db *gorm.DB, redis *redis.Client) OrderRepository {
	return &orderRepository{
		db:    db,
		redis: redis,
	}
}

func (r *orderRepository) Create(order *models.Order) error {
	ctx := context.Background()

	if err := r.db.Create(order).Error; err != nil {
		return err
	}

	cacheKey := getCacheKey(order.ProductID)

	// Update the cache if it exists
	cachedOrders, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var orders []models.Order
		if err := json.Unmarshal([]byte(cachedOrders), &orders); err == nil {
			orders = append(orders, *order)
			if updatedJSON, err := json.Marshal(orders); err == nil {
				r.redis.Set(ctx, cacheKey, updatedJSON, 15*time.Minute)
				return nil
			}
		}
	}

	// If the cache doesn't exist or update failed, delete the cache key
	r.redis.Del(ctx, cacheKey)
	return nil
}

func (r *orderRepository) GetByProductID(productID uint) ([]models.Order, error) {
	// Try getting from cache
	ctx := context.Background()
	cacheKey := getCacheKey(productID)

	cachedOrders, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var orders []models.Order
		err = json.Unmarshal([]byte(cachedOrders), &orders)
		if err == nil {
			return orders, nil
		}
	}

	// If there are no entry in cache, get from DB, then store in cache
	var orders []models.Order
	err = r.db.Where(&models.Order{ProductID: productID}).Find(&orders).Error
	if err != nil {
		return nil, err
	}

	if ordersJson, err := json.Marshal(orders); err == nil {
		r.redis.Set(ctx, cacheKey, ordersJson, 15*time.Minute)
	}

	return orders, nil
}

func getCacheKey(productID uint) string {
	return fmt.Sprintf("orders:product:%d", productID)
}
