package services_test

import (
	"errors"
	"testing"

	productErrors "github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/errors"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockOrderRepo struct{ mock.Mock }
type MockProductRepo struct{ mock.Mock }
type MockRabbitMQ struct{ mock.Mock }

// Order repository methods
func (m *MockOrderRepo) Create(order *models.Order) error {
	args := m.Called(order)
	return args.Error(0)
}

func (m *MockOrderRepo) GetByProductID(productID uint) ([]models.Order, error) {
	args := m.Called(productID)
	return args.Get(0).([]models.Order), args.Error(1)
}

// Product repository methods
func (m *MockProductRepo) GetByID(productID uint) (*models.Product, error) {
	args := m.Called(productID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

// RabbitMQ mock
func (m *MockRabbitMQ) PublishOrderCreated(order *models.Order) error {
	args := m.Called(order)
	return args.Error(0)
}

func (m *MockRabbitMQ) Close() {
	m.Called()
}

// #########
// # Tests #
// #########
func TestCreateOrder_Success(t *testing.T) {
	orderRepo := new(MockOrderRepo)
	productRepo := new(MockProductRepo)
	rabbit := new(MockRabbitMQ)

	svc := services.NewOrderService(orderRepo, productRepo, rabbit)

	order := &models.Order{ProductID: 1, TotalPrice: 1000, Status: "pending"}
	product := &models.Product{ID: 1, Quantity: 10, Name: "Keyboard", Price: 1000}

	productRepo.On("GetByID", uint(1)).Return(product, nil)
	orderRepo.On("Create", order).Return(nil)
	rabbit.On("PublishOrderCreated", order).Return(nil)

	err := svc.CreateOrder(order)

	assert.NoError(t, err)
	productRepo.AssertExpectations(t)
	orderRepo.AssertExpectations(t)
	rabbit.AssertExpectations(t)
}

func TestCreateOrder_ProductNotFound(t *testing.T) {
	orderRepo := new(MockOrderRepo)
	productRepo := new(MockProductRepo)
	rabbit := new(MockRabbitMQ)

	svc := services.NewOrderService(orderRepo, productRepo, rabbit)

	order := &models.Order{ProductID: 999}

	productRepo.On("GetByID", uint(999)).
		Return(nil, &productErrors.ProductNotFoundError{ProductID: 999})

	err := svc.CreateOrder(order)

	assert.Error(t, err)
	assert.IsType(t, &productErrors.ProductNotFoundError{}, err)
	orderRepo.AssertNotCalled(t, "Create")
	rabbit.AssertNotCalled(t, "PublishOrderCreated")
}

func TestCreateOrder_OutOfStock(t *testing.T) {
	orderRepo := new(MockOrderRepo)
	productRepo := new(MockProductRepo)
	rabbit := new(MockRabbitMQ)

	svc := services.NewOrderService(orderRepo, productRepo, rabbit)

	order := &models.Order{ProductID: 1}
	product := &models.Product{ID: 1, Quantity: 0}

	productRepo.On("GetByID", uint(1)).Return(product, nil)

	err := svc.CreateOrder(order)

	assert.Error(t, err)
	assert.IsType(t, &productErrors.ProductOutOfStockError{}, err)
	orderRepo.AssertNotCalled(t, "Create")
	rabbit.AssertNotCalled(t, "PublishOrderCreated")
}

func TestCreateOrder_OrderRepoError(t *testing.T) {
	orderRepo := new(MockOrderRepo)
	productRepo := new(MockProductRepo)
	rabbit := new(MockRabbitMQ)

	svc := services.NewOrderService(orderRepo, productRepo, rabbit)

	order := &models.Order{ProductID: 1}
	product := &models.Product{ID: 1, Quantity: 10}

	productRepo.On("GetByID", uint(1)).Return(product, nil)
	orderRepo.On("Create", order).Return(errors.New("db error"))

	err := svc.CreateOrder(order)

	assert.Error(t, err)
	assert.EqualError(t, err, "db error")
	rabbit.AssertNotCalled(t, "PublishOrderCreated")
}

func TestCreateOrder_PublishError(t *testing.T) {
	orderRepo := new(MockOrderRepo)
	productRepo := new(MockProductRepo)
	rabbit := new(MockRabbitMQ)

	svc := services.NewOrderService(orderRepo, productRepo, rabbit)

	order := &models.Order{ProductID: 1}
	product := &models.Product{ID: 1, Quantity: 10}

	productRepo.On("GetByID", uint(1)).Return(product, nil)
	orderRepo.On("Create", order).Return(nil)
	rabbit.On("PublishOrderCreated", order).Return(errors.New("rabbitmq error"))

	err := svc.CreateOrder(order)

	assert.NoError(t, err, "Publish error should not block order creation")
	rabbit.AssertCalled(t, "PublishOrderCreated", order)
}
