package services

import (
	"errors"
	"fmt"

	productErrors "github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/errors"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/events"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/repository"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
	rabbitMQ    *events.RabbitMQ
}

func NewOrderService(
	orderRepo *repository.OrderRepository,
	productRepo *repository.ProductRepository,
	rabbitMQ *events.RabbitMQ,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		rabbitMQ:    rabbitMQ,
	}
}

func (s *OrderService) CreateOrder(order *models.Order) error {
	// Fetch product info from `product-service`
	_, err := s.productRepo.GetByID(order.ProductID)
	if err != nil {
		var productNotFoundErr *productErrors.ProductNotFoundError
		if errors.As(err, &productNotFoundErr) {
			return err
		}

		var productServiceErr *productErrors.ProductServiceError
		if errors.As(err, &productServiceErr) {
			return fmt.Errorf("product service error: %w", err)
		}

		return fmt.Errorf("unknown error while verifying product: %w", err)
	}

	err = s.orderRepo.Create(order)
	if err != nil {
		return err
	}

	//TODO: publish order created event here

	return nil
}

func (s *OrderService) GetOrdersByProductID(productID uint) ([]models.Order, error) {
	return s.orderRepo.GetByProductID(productID)
}
