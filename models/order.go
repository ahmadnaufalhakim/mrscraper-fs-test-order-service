package models

import "time"

type Order struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	ProductID  uint      `json:"productId"`
	TotalPrice float64   `json:"totalPrice"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
}

type OrderCreatedEvent struct {
	OrderID    uint    `json:"orderId"`
	ProductID  uint    `json:"productId"`
	TotalPrice float64 `json:"totalPrice"`
	Quantity   int     `json:"quantity"`
	Status     string  `json:"status"`
}
