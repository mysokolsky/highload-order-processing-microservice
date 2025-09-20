package db

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	
	"demo-service/internal/orders"
)

// PostgresRepo реализует OrderRepository для PostgreSQL
type PostgresRepo struct {
	pool *pgxpool.Pool
}

// NewPostgresRepo создает новый PostgreSQL репозиторий
func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

// UpsertOrder создает новый заказ или обновляет существующий
func (r *PostgresRepo) UpsertOrder(ctx context.Context, order *orders.Order) error {
	// Проверяем существование заказа
	exists, err := r.OrderExists(ctx, order.OrderUID)
	if err != nil {
		return fmt.Errorf("failed to check order existence: %w", err)
	}
	
	if exists {
		return r.UpdateOrder(ctx, order)
	}
	
	return r.insertOrder(ctx, order)
}

// insertOrder вставляет новый заказ
func (r *PostgresRepo) insertOrder(ctx context.Context, order *orders.Order) error {
	// Начинаем транзакцию
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) // Автоматический rollback если не будет Commit

	// Сохраняем основной заказ
	if err := r.saveOrderMain(ctx, tx, order); err != nil {
		return fmt.Errorf("failed to save order: %w", err)
	}

	// Сохраняем доставку - ВАЖНО: проверяем что структура валидна
	if err := r.saveDelivery(ctx, tx, order); err != nil {
		return fmt.Errorf("failed to save delivery: %w", err)
	}

	// Сохраняем платеж
	if err := r.savePayment(ctx, tx, order); err != nil {
		return fmt.Errorf("failed to save payment: %w", err)
	}

	// Сохраняем товары
	if err := r.saveItems(ctx, tx, order); err != nil {
		return fmt.Errorf("failed to save items: %w", err)
	}

	// Коммитим транзакцию только если все прошло успешно
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetOrder получает заказ по ID
func (r *PostgresRepo) GetOrder(ctx context.Context, orderUID string) (*orders.Order, error) {
	order := &orders.Order{}

	// Получаем основную информацию о заказе
	err := r.pool.QueryRow(ctx, `
		SELECT order_uid, track_number, entry, locale, internal_signature, 
		       customer_id, delivery_service, shardkey, sm_id, 
		       date_created, oof_shard, last_activity
		FROM orders WHERE order_uid = $1
	`, orderUID).Scan(
		&order.OrderUID, &order.TrackNumber, &order.Entry, &order.Locale,
		&order.InternalSign, &order.CustomerID, &order.DeliveryService,
		&order.ShardKey, &order.SmID, &order.DateCreated, &order.OofShard,
		&order.LastActivity,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, orders.ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	// Получаем информацию о доставке
	if err := r.getDelivery(ctx, orderUID, &order.Delivery); err != nil {
		return nil, fmt.Errorf("failed to get delivery: %w", err)
	}

	// Получаем информацию о платеже
	if err := r.getPayment(ctx, orderUID, &order.Payment); err != nil {
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	// Получаем товары
	if err := r.getItems(ctx, orderUID, &order.Items); err != nil {
		return nil, fmt.Errorf("failed to get items: %w", err)
	}

	return order, nil
}

// UpdateOrder обновляет существующий заказ
func (r *PostgresRepo) UpdateOrder(ctx context.Context, order *orders.Order) error {
	// Для простоты реализуем как удаление + вставку в одной транзакции
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Удаляем старые данные (каскадное удаление сработает автоматически)
	_, err = tx.Exec(ctx, "DELETE FROM orders WHERE order_uid = $1", order.OrderUID)
	if err != nil {
		return fmt.Errorf("failed to delete old order: %w", err)
	}

	// Вставляем новые данные
	if err := r.saveOrderMain(ctx, tx, order); err != nil {
		return fmt.Errorf("failed to save order: %w", err)
	}
	if err := r.saveDelivery(ctx, tx, order); err != nil {
		return fmt.Errorf("failed to save delivery: %w", err)
	}
	if err := r.savePayment(ctx, tx, order); err != nil {
		return fmt.Errorf("failed to save payment: %w", err)
	}
	if err := r.saveItems(ctx, tx, order); err != nil {
		return fmt.Errorf("failed to save items: %w", err)
	}

	return tx.Commit(ctx)
}

// GetLatestOrders получает последние N заказов
func (r *PostgresRepo) GetLatestOrders(ctx context.Context, limit int) ([]*orders.Order, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT order_uid FROM orders 
		ORDER BY last_activity DESC 
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest orders: %w", err)
	}
	defer rows.Close()

	var result []*orders.Order
	for rows.Next() {
		var orderUID string
		if err := rows.Scan(&orderUID); err != nil {
			return nil, fmt.Errorf("failed to scan order UID: %w", err)
		}

		order, err := r.GetOrder(ctx, orderUID)
		if err != nil {
			continue // пропускаем поврежденные записи
		}
		result = append(result, order)
	}

	return result, rows.Err()
}

// UpdateLastActivity обновляет время последнего обращения
func (r *PostgresRepo) UpdateLastActivity(ctx context.Context, orderUID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE orders SET last_activity = NOW() WHERE order_uid = $1
	`, orderUID)
	return err
}

// OrderExists проверяет существование заказа
func (r *PostgresRepo) OrderExists(ctx context.Context, orderUID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM orders WHERE order_uid = $1)
	`, orderUID).Scan(&exists)
	return exists, err
}

// Вспомогательные методы для сохранения

func (r *PostgresRepo) saveOrderMain(ctx context.Context, tx pgx.Tx, order *orders.Order) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO orders (
			order_uid, track_number, entry, locale, internal_signature,
			customer_id, delivery_service, shardkey, sm_id, date_created,
			oof_shard, last_activity
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
	`,
		order.OrderUID, order.TrackNumber, order.Entry, order.Locale,
		order.InternalSign, order.CustomerID, order.DeliveryService, 
		order.ShardKey, order.SmID, order.DateCreated, order.OofShard,
	)
	return err
}

func (r *PostgresRepo) saveDelivery(ctx context.Context, tx pgx.Tx, order *orders.Order) error {
	// КРИТИЧНО: Проверяем что у нас есть данные о доставке
	if order.Delivery.Name == "" || order.Delivery.Phone == "" || 
	   order.Delivery.City == "" || order.Delivery.Address == "" ||
	   order.Delivery.Region == "" {
		return fmt.Errorf("delivery data is incomplete: missing required fields")
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO delivery (
			order_uid, name, phone, zip, city, address, region, email
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`,
		order.OrderUID, order.Delivery.Name, order.Delivery.Phone,
		order.Delivery.Zip, order.Delivery.City, order.Delivery.Address, 
		order.Delivery.Region, order.Delivery.Email,
	)
	return err
}

func (r *PostgresRepo) savePayment(ctx context.Context, tx pgx.Tx, order *orders.Order) error {
	// КРИТИЧНО: Проверяем что у нас есть данные об оплате
	if order.Payment.Transaction == "" || order.Payment.Currency == "" ||
	   order.Payment.Provider == "" {
		return fmt.Errorf("payment data is incomplete: missing required fields")
	}

	_, err := tx.Exec(ctx, `
		INSERT INTO payment (
			transaction, request_id, currency, provider, amount,
			payment_dt, bank, delivery_cost, goods_total, custom_fee
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`,
		order.Payment.Transaction, order.Payment.RequestID,
		order.Payment.Currency, order.Payment.Provider, order.Payment.Amount,
		order.Payment.PaymentDT, order.Payment.Bank, order.Payment.DeliveryCost, 
		order.Payment.GoodsTotal, order.Payment.CustomFee,
	)
	return err
}

func (r *PostgresRepo) saveItems(ctx context.Context, tx pgx.Tx, order *orders.Order) error {
	// КРИТИЧНО: Проверяем что у нас есть товары
	if len(order.Items) == 0 {
		return fmt.Errorf("no items provided for order")
	}

	for i, item := range order.Items {
		// Проверяем обязательные поля товара
		if item.ChrtID == 0 || item.TrackNumber == "" || item.NmID == 0 {
			return fmt.Errorf("item %d is incomplete: missing required fields", i)
		}

		_, err := tx.Exec(ctx, `
			INSERT INTO items (
				order_uid, chrt_id, track_number, price, rid, name,
				sale, size, total_price, nm_id, brand, status
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		`,
			order.OrderUID, item.ChrtID, item.TrackNumber, item.Price,
			item.Rid, item.Name, item.Sale, item.Size, item.TotalPrice, 
			item.NmID, item.Brand, item.Status,
		)
		if err != nil {
			return fmt.Errorf("failed to save item %d: %w", i, err)
		}
	}
	return nil
}

// Вспомогательные методы для получения данных

func (r *PostgresRepo) getDelivery(ctx context.Context, orderUID string, delivery *orders.Delivery) error {
	var zip, email sql.NullString
	
	err := r.pool.QueryRow(ctx, `
		SELECT name, phone, zip, city, address, region, email
		FROM delivery WHERE order_uid = $1
	`, orderUID).Scan(
		&delivery.Name, &delivery.Phone, &zip, &delivery.City,
		&delivery.Address, &delivery.Region, &email,
	)
	if err != nil {
		return err
	}

	delivery.OrderUID = orderUID
	if zip.Valid {
		delivery.Zip = &zip.String
	}
	if email.Valid {
		delivery.Email = &email.String
	}

	return nil
}

func (r *PostgresRepo) getPayment(ctx context.Context, orderUID string, payment *orders.Payment) error {
	var requestID, bank sql.NullString

	err := r.pool.QueryRow(ctx, `
		SELECT transaction, request_id, currency, provider, amount,
		       payment_dt, bank, delivery_cost, goods_total, custom_fee
		FROM payment WHERE transaction = $1
	`, orderUID).Scan(
		&payment.Transaction, &requestID, &payment.Currency,
		&payment.Provider, &payment.Amount, &payment.PaymentDT,
		&bank, &payment.DeliveryCost, &payment.GoodsTotal,
		&payment.CustomFee,
	)
	if err != nil {
		return err
	}

	if requestID.Valid {
		payment.RequestID = &requestID.String
	}
	if bank.Valid {
		payment.Bank = &bank.String
	}

	return nil
}

func (r *PostgresRepo) getItems(ctx context.Context, orderUID string, items *[]orders.Item) error {
	rows, err := r.pool.Query(ctx, `
		SELECT id, chrt_id, track_number, price, rid, name,
		       sale, size, total_price, nm_id, brand, status
		FROM items WHERE order_uid = $1 ORDER BY id
	`, orderUID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var item orders.Item
		var rid, name, size, brand sql.NullString

		err := rows.Scan(
			&item.ID, &item.ChrtID, &item.TrackNumber, &item.Price,
			&rid, &name, &item.Sale, &size, &item.TotalPrice,
			&item.NmID, &brand, &item.Status,
		)
		if err != nil {
			return err
		}

		item.OrderUID = orderUID
		if rid.Valid {
			item.Rid = &rid.String
		}
		if name.Valid {
			item.Name = &name.String
		}
		if size.Valid {
			item.Size = &size.String
		}
		if brand.Valid {
			item.Brand = &brand.String
		}

		*items = append(*items, item)
	}

	return rows.Err()
}