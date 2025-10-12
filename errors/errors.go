package errors

import "fmt"

type ProductNotFoundError struct {
	ProductID uint
}

func (e *ProductNotFoundError) Error() string {
	return fmt.Sprintf("Product with id=%d not found", e.ProductID)
}

type ProductServiceError struct {
	StatusCode int
	Message    string
}

func (e *ProductServiceError) Error() string {
	return fmt.Sprintf("Product service error: %s (status: %d)", e.Message, e.StatusCode)
}
