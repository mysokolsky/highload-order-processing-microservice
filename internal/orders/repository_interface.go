package orders

import (
	"context"
	// "github.com/shopspring/decimal"
)

// OrderRepository определяет интерфейс для работы с заказами
type OrderRepository interface {
	// UpsertOrder создает новый заказ или обновляет существующий
	UpsertOrder(ctx context.Context, order *Order) error

	// GetOrder получает заказ по ID
	GetOrder(ctx context.Context, orderUID string) (*Order, error)

	// UpdateOrder обновляет существующий заказ
	UpdateOrder(ctx context.Context, order *Order) error

	// GetLatestOrders получает последние N заказов для кеша
	GetLatestOrders(ctx context.Context, limit int) ([]*Order, error)

	// UpdateLastActivity обновляет время последнего обращения к заказу
	UpdateLastActivity(ctx context.Context, orderUID string) error

	// OrderExists проверяет существование заказа
	OrderExists(ctx context.Context, orderUID string) (bool, error)
}
