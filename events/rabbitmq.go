package events

import (
	"encoding/json"

	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQ interface {
	PublishOrderCreated(order *models.Order) error
	Close()
}

type rabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQ(url string) (RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	channel, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// Create `order-service`'s exchange
	err = channel.ExchangeDeclare(
		"order.events",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	// Declare queue
	_, err = channel.QueueDeclare(
		"order.queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	// Bind the queue to `order-service`'s exchange
	err = channel.QueueBind(
		"order.queue",
		"order.created",
		"order.events",
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	return &rabbitMQ{
		conn:    conn,
		channel: channel,
	}, nil
}

func (r *rabbitMQ) PublishOrderCreated(order *models.Order) error {
	// Create event payload with pattern
	message := map[string]any{
		"pattern": "order.created",
		"data": models.OrderCreatedEvent{
			OrderID:    order.ID,
			ProductID:  order.ProductID,
			TotalPrice: order.TotalPrice,
			Quantity:   1, // prototype
			Status:     order.Status,
		},
	}

	// Convert to JSON
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}

	// Publish to RabbitMQ
	return r.channel.Publish(
		"order.events",
		"order.created",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Type:        "order.created",
			Body:        body,
		},
	)
}

func (r *rabbitMQ) Close() {
	if r.channel != nil {
		r.channel.Close()
	}

	if r.conn != nil {
		r.conn.Close()
	}
}
