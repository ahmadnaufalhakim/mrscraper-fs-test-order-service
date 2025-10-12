package repository

import (
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *OrderRepository) GetByProductID(productID uint) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.Where(&models.Order{ProductID: productID}).Find(&orders).Error
	if err != nil {
		return nil, err
	}

	return orders, nil
}
