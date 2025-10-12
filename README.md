# Order Service

A **Golang** microservice for managing customer orders with caching and event-driven architecture.

## Architecture

This microservice is built with:
- **Gin** - Golang HTTP framework for building REST APIs
- **GORM** - ORM for database operations
- **PostgreSQL** - Primary database
- **Redis** - Caching layer
- **RabbitMQ** - Message broker for publishing `order.created` events
- **Testify** - Golang unit testing framework

### Key Features
- Order creation and read operations
- Redis caching for improved performance
- Microservice communication via RabbitMQ

### Event Flows
1. **Product created** (from [`product microservice`](https://github.com/ahmadnaufalhakim/mrscraper-fs-test-product-service)):
   - `product-service` emits `product.created` event (currently not being listened) to RabbitMQ

2. **Order Creation**
   - Before order is created, `order-service` hits `product-service`'s API to check whether the product exists or if the product is in stock.
   - If not, failed to create the order. Else, the order is created, and `order-service` emits an `order.created` event to RabbitMQ, ready to be handled by `product-service`.
   - Updates cache

## Running Locally

### Prerequisites
- Docker
- Docker Compose
- Go 1.24+ (for running tests locally)

### Setup Steps

0. Create external Docker network:
```bash
docker network create shared-net
```

1. Clone the repository:
```bash
git clone https://github.com/ahmadnaufalhakim/mrscraper-fs-test-product-service.git
cd mrscraper-fs-test-product-service
```

2. Copy environment file:
```bash
cp .env.sample .env
```

3. Start the services:
```bash
docker-compose up --build
```

### Quick Verification
After running `docker-compose up --build`, verify that all containers are running:

```bash
docker ps
```

Expected containers:
- `order-service`
- `order-db`
- `order-redis`

## API Endpoints

### Create Order
```http
POST http://localhost:5000/orders
Content-Type: application/json

{
	"productId": 1,
	"totalPrice": 25000,
	"status": "PENDING"
}
```

### Get Orders by product ID
```http
GET http://localhost:5000/orders/product/1
```

## Testing

Run unit tests:
```bash
go test ./services/
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| DATABASE_TYPE | Database type | postgresql |
| DATABASE_HOST | PostgreSQL host | postgres |
| DATABASE_PORT | PostgreSQL port | 5432 |
| DATABASE_USERNAME | Database username | db_username |
| DATABASE_PASSWORD | Database password | db_password |
| DATABASE_NAME | Database name | product_db |
| RABBITMQ_HOST | RabbitMQ host | rabbitmq |
| RABBITMQ_PORT | RabbitMQ port | 5672 |
| RABBITMQ_USER | RabbitMQ username | rmq_username |
| RABBITMQ_PASS | RabbitMQ password | rmq_password |
| REDIS_HOST | Redis host | redis |
| REDIS_PORT | Redis port | 6379 |
| GIN_MODE | Gin server mode | debug |
| HOST | Service host | 0.0.0.0 |
| PORT | Service port | 4000 |
