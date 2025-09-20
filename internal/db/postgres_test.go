// postgres_test.go
package db

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"demo-service/internal/orders"
)

type Executor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

var (
	testRepo      *PostgresRepo
	testCleanup   func()
	testCtx       = context.Background()
	postgresReady = false
)

// TestMain запускает Postgres один раз для всего пакета
func TestMain(m *testing.M) {
	ctx := context.Background()

	// Запускаем контейнер Postgres
	postgresContainer, err := postgres.Run(ctx,
		"postgres:16.4",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("testuser"),
		postgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		panic(err)
	}

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic(err)
	}

	dbConfig := Config{
		URL:               connStr,
		MaxConnections:    5,
		MinConnections:    1,
		MaxConnectionLife: 5 * time.Minute,
		MaxConnectionIdle: 30 * time.Second,
	}

	pool, err := Connect(ctx, dbConfig)
	if err != nil {
		panic(err)
	}

	// Создаём таблицы
	if err := createTestTables(ctx, pool); err != nil {
		panic(err)
	}

	testRepo = NewPostgresRepo(pool)
	postgresReady = true

	testCleanup = func() {
		pool.Close()
		postgresContainer.Terminate(ctx)
	}

	// Запуск тестов
	code := m.Run()

	// Завершение
	testCleanup()
	os.Exit(code)
}

func createTestTables(ctx context.Context, db Executor) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS orders (
            order_uid VARCHAR(32) PRIMARY KEY,
            track_number VARCHAR(32) NOT NULL,
            entry VARCHAR(16) NOT NULL,
            locale VARCHAR(8) NOT NULL,
            internal_signature VARCHAR(128),
            customer_id VARCHAR(64),
            delivery_service VARCHAR(64),
            shardkey VARCHAR(8),
            sm_id INT,
            date_created TIMESTAMPTZ NOT NULL,
            oof_shard VARCHAR(8),
            last_activity TIMESTAMPTZ NOT NULL DEFAULT NOW()
        )`,
		`CREATE TABLE IF NOT EXISTS delivery (
            order_uid VARCHAR(32) PRIMARY KEY,
            name VARCHAR(128) NOT NULL,
            phone VARCHAR(32) NOT NULL,
            zip VARCHAR(16),
            city VARCHAR(64) NOT NULL,
            address VARCHAR(256) NOT NULL,
            region VARCHAR(64) NOT NULL,
            email VARCHAR(128),
            CONSTRAINT fk_delivery_order FOREIGN KEY(order_uid) REFERENCES orders(order_uid) ON DELETE CASCADE
        )`,
		`CREATE TABLE IF NOT EXISTS payment (
            transaction VARCHAR(32) PRIMARY KEY,
            request_id VARCHAR(64),
            currency VARCHAR(16) NOT NULL,
            provider VARCHAR(64) NOT NULL,
            amount DECIMAL(15,2) NOT NULL CHECK (amount >= 0),
            payment_dt BIGINT NOT NULL,
            bank VARCHAR(64),
            delivery_cost DECIMAL(15,2) NOT NULL CHECK (delivery_cost >= 0),
            goods_total DECIMAL(15,2) NOT NULL CHECK (goods_total >= 0),
            custom_fee DECIMAL(15,2) NOT NULL CHECK (custom_fee >= 0),
            CONSTRAINT fk_payment_order FOREIGN KEY(transaction) REFERENCES orders(order_uid) ON DELETE CASCADE
        )`,
		`CREATE TABLE IF NOT EXISTS items (
            id SERIAL PRIMARY KEY,
            order_uid VARCHAR(32) NOT NULL,
            chrt_id BIGINT NOT NULL,
            track_number VARCHAR(32) NOT NULL,
            price DECIMAL(15,2) NOT NULL CHECK (price >= 0),
            rid VARCHAR(64),
            name VARCHAR(128),
            sale INT NOT NULL CHECK (sale >= 0 AND sale <= 100),
            size VARCHAR(16),
            total_price DECIMAL(15,2) NOT NULL CHECK (total_price >= 0),
            nm_id BIGINT NOT NULL,
            brand VARCHAR(64),
            status INT NOT NULL,
            CONSTRAINT fk_items_order FOREIGN KEY(order_uid) REFERENCES orders(order_uid) ON DELETE CASCADE
        )`,
	}

	for _, query := range queries {
		if _, err := db.Exec(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

// очистка таблиц перед каждым тестом
func truncateTables(t *testing.T) {
	queries := []string{
		"TRUNCATE TABLE items CASCADE",
		"TRUNCATE TABLE payment CASCADE",
		"TRUNCATE TABLE delivery CASCADE",
		"TRUNCATE TABLE orders CASCADE",
	}
	for _, q := range queries {
		_, err := testRepo.pool.Exec(testCtx, q)
		require.NoError(t, err)
	}
}

func createTestOrder(orderUID string) *orders.Order {
	return &orders.Order{
		OrderUID:    orderUID,
		TrackNumber: "TEST123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: orders.Delivery{
			OrderUID: orderUID,
			Name:     "Test User",
			Phone:    "+1234567890",
			City:     "Test City",
			Address:  "Test Address",
			Region:   "Test Region",
		},
		Payment: orders.Payment{
			Transaction:  orderUID,
			Currency:     "USD",
			Provider:     "test",
			Amount:       decimal.NewFromInt(100),
			PaymentDT:    time.Now().Unix(),
			DeliveryCost: decimal.NewFromInt(50),
			GoodsTotal:   decimal.NewFromInt(50),
			CustomFee:    decimal.Zero,
		},
		Items: []orders.Item{
			{
				OrderUID:    orderUID,
				ChrtID:      12345,
				TrackNumber: "TEST123",
				Price:       decimal.NewFromInt(50),
				Sale:        0,
				TotalPrice:  decimal.NewFromInt(50),
				NmID:        67890,
				Status:      200,
			},
		},
	}
}

// --- Тесты ---

func TestPostgresRepo_UpsertOrder(t *testing.T) {
	require.True(t, postgresReady, "Postgres is not ready")
	truncateTables(t)

	order := createTestOrder("test123")

	err := testRepo.UpsertOrder(testCtx, order)
	require.NoError(t, err)

	exists, err := testRepo.OrderExists(testCtx, "test123")
	require.NoError(t, err)
	assert.True(t, exists)

	retrieved, err := testRepo.GetOrder(testCtx, "test123")
	require.NoError(t, err)
	assert.Equal(t, order.OrderUID, retrieved.OrderUID)
	assert.Equal(t, order.Delivery.Name, retrieved.Delivery.Name)
	assert.True(t, order.Payment.Amount.Equal(retrieved.Payment.Amount))
	assert.Len(t, retrieved.Items, 1)
}

func TestPostgresRepo_GetOrder_NotFound(t *testing.T) {
	truncateTables(t)

	order, err := testRepo.GetOrder(testCtx, "notfound")
	assert.Nil(t, order)
	assert.Equal(t, orders.ErrOrderNotFound, err)
}

func TestPostgresRepo_UpdateOrder(t *testing.T) {
	truncateTables(t)

	order := createTestOrder("test123")
	require.NoError(t, testRepo.UpsertOrder(testCtx, order))

	order.Delivery.Name = "Updated Name"
	order.Payment.Amount = decimal.NewFromInt(200)
	require.NoError(t, testRepo.UpdateOrder(testCtx, order))

	retrieved, err := testRepo.GetOrder(testCtx, "test123")
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", retrieved.Delivery.Name)
	assert.True(t, decimal.NewFromInt(200).Equal(retrieved.Payment.Amount))
}

func TestPostgresRepo_GetLatestOrders(t *testing.T) {
	truncateTables(t)

	ordersList := []*orders.Order{
		createTestOrder("order1"),
		createTestOrder("order2"),
		createTestOrder("order3"),
	}
	for _, o := range ordersList {
		require.NoError(t, testRepo.UpsertOrder(testCtx, o))
		time.Sleep(10 * time.Millisecond)
	}

	latest, err := testRepo.GetLatestOrders(testCtx, 2)
	require.NoError(t, err)
	assert.Len(t, latest, 2)
	assert.Equal(t, "order3", latest[0].OrderUID)
	assert.Equal(t, "order2", latest[1].OrderUID)
}

func TestPostgresRepo_UpdateLastActivity(t *testing.T) {
	truncateTables(t)

	order := createTestOrder("test123")
	require.NoError(t, testRepo.UpsertOrder(testCtx, order))

	retrieved1, _ := testRepo.GetOrder(testCtx, "test123")
	initial := retrieved1.LastActivity

	time.Sleep(100 * time.Millisecond)
	require.NoError(t, testRepo.UpdateLastActivity(testCtx, "test123"))

	retrieved2, _ := testRepo.GetOrder(testCtx, "test123")
	assert.True(t, retrieved2.LastActivity.After(initial))
}

// ИСПРАВЛЕННЫЙ ТЕСТ: Теперь правильно проверяет откат транзакции
func TestPostgresRepo_TransactionRollback(t *testing.T) {
	truncateTables(t)

	// Создаем некорректный заказ - без данных доставки
	order := &orders.Order{
		OrderUID:    "invalid123",
		TrackNumber: "TEST123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		// ВАЖНО: НЕТ delivery данных - это должно привести к ошибке
		Payment: orders.Payment{
			Transaction:  "invalid123",
			Currency:     "USD",
			Provider:     "test",
			Amount:       decimal.NewFromInt(100),
			PaymentDT:    time.Now().Unix(),
			DeliveryCost: decimal.NewFromInt(50),
			GoodsTotal:   decimal.NewFromInt(50),
			CustomFee:    decimal.Zero,
		},
		Items: []orders.Item{
			{
				OrderUID:    "invalid123",
				ChrtID:      12345,
				TrackNumber: "TEST123",
				Price:       decimal.NewFromInt(50),
				Sale:        0,
				TotalPrice:  decimal.NewFromInt(50),
				NmID:        67890,
				Status:      200,
			},
		},
	}

	// Это должно привести к ошибке из-за пустых данных доставки
	err := testRepo.UpsertOrder(testCtx, order)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "delivery")

	// Проверяем что заказ НЕ был вставлен (транзакция откатилась)
	exists, err := testRepo.OrderExists(testCtx, "invalid123")
	require.NoError(t, err)
	assert.False(t, exists)

	// Проверяем что никаких данных в связанных таблицах тоже нет
	var count int
	err = testRepo.pool.QueryRow(testCtx, "SELECT COUNT(*) FROM orders WHERE order_uid = $1", "invalid123").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	err = testRepo.pool.QueryRow(testCtx, "SELECT COUNT(*) FROM delivery WHERE order_uid = $1", "invalid123").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	err = testRepo.pool.QueryRow(testCtx, "SELECT COUNT(*) FROM payment WHERE transaction = $1", "invalid123").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	err = testRepo.pool.QueryRow(testCtx, "SELECT COUNT(*) FROM items WHERE order_uid = $1", "invalid123").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

// // Новый тест: Проверка валидации на уровне базы данных
// func TestPostgresRepo_DatabaseConstraints(t *testing.T) {
// 	truncateTables(t)

// 	// Пытаемся вставить заказ с некорректными данными через прямой SQL
// 	// (минуя валидацию приложения)
// 	_, err := testRepo.pool.Exec(testCtx, `
// 		INSERT INTO orders (order_uid, track_number, entry, locale, date_created)
// 		VALUES ('test', 'TRACK', 'WBIL', 'en', NOW())
// 	`)
// 	require.NoError(t, err)

// 	// Пытаемся вставить delivery с пустым именем - должно упасть по NOT NULL
// 	_, err = testRepo.pool.Exec(testCtx, `
// 		INSERT INTO delivery (order_uid, name, phone, city, address, region)
// 		VALUES ('test', '', '+123', 'City', 'Addr', 'Region')
// 	`)
// 	// Некоторые БД могут пропустить пустую строку, поэтому проверяем общую ошибку
// 	assert.Error(t, err)
// }
