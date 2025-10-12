package repository

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/errors"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
)

type ProductRepository interface {
	GetByID(productID uint) (*models.Product, error)
}

type productRepository struct {
	baseURL string
}

func NewProductRepository(baseURL string) ProductRepository {
	return &productRepository{
		baseURL: baseURL,
	}
}

func (r *productRepository) GetByID(productID uint) (*models.Product, error) {
	resp, err := http.Get(fmt.Sprintf("%s/products/%d", r.baseURL, productID))
	if err != nil {
		return nil, &errors.ProductServiceError{
			StatusCode: http.StatusInternalServerError,
			Message:    err.Error(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, &errors.ProductNotFoundError{
			ProductID: productID,
		}
	}

	if resp.StatusCode != http.StatusOK {
		return nil, &errors.ProductServiceError{
			StatusCode: resp.StatusCode,
			Message:    "unexpected response from product service",
		}
	}

	var product models.Product
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, &errors.ProductServiceError{
			StatusCode: http.StatusInternalServerError,
			Message:    err.Error(),
		}
	}

	return &product, nil
}
