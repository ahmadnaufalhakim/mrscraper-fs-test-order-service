package services

import (
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/events"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/repository"
)

type OrderService struct {
	repo     *repository.OrderRepository
	rabbitMQ *events.RabbitMQ
}

func NewOrderService(repo *repository.OrderRepository, rabbitMQ *events.RabbitMQ) *OrderService {
	return &OrderService{
		repo:     repo,
		rabbitMQ: rabbitMQ,
	}
}

func (s *OrderService) CreateOrder(order *models.Order) error {
	//TODO: fetch product info from `product-service`
	//		to make sure product exists and quantity
	//		is still sufficient

	err := s.repo.Create(order)
	if err != nil {
		return err
	}

	return nil
}

func (s *OrderService) GetOrdersByProductID(productID uint) ([]models.Order, error) {
	return s.repo.GetByProductID(productID)
}
