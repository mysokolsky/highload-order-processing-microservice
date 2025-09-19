package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config содержит конфигурацию подключения к базе данных
type Config struct {
	URL                string
	MaxConnections     int
	MinConnections     int
	MaxConnectionLife  time.Duration
	MaxConnectionIdle  time.Duration
}

// Connect устанавливает соединение с PostgreSQL
func Connect(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	// Конфигурируем пул соединений
	config, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Настройки пула
	config.MaxConns = int32(cfg.MaxConnections)
	config.MinConns = int32(cfg.MinConnections)
	config.MaxConnLifetime = cfg.MaxConnectionLife
	config.MaxConnIdleTime = cfg.MaxConnectionIdle
	
	// Настройки здоровья соединений
	config.HealthCheckPeriod = 30 * time.Second

	// Создаем пул соединений
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Проверяем соединение
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

// Close закрывает пул соединений
func Close(pool *pgxpool.Pool) {
	if pool != nil {
		pool.Close()
	}
}

// HealthCheck проверяет состояние базы данных
func HealthCheck(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return fmt.Errorf("database pool is nil")
	}

	// Проверяем соединение
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Проверяем что можем выполнить простой запрос
	var result int
	err := pool.QueryRow(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("database query failed: %w", err)
	}

	if result != 1 {
		return fmt.Errorf("database query returned unexpected result: %d", result)
	}

	return nil
}

// GetPoolStats возвращает статистику пула соединений
func GetPoolStats(pool *pgxpool.Pool) (*pgxpool.Stat, error) {
	if pool == nil {
		return nil, fmt.Errorf("database pool is nil")
	}
	
	stat := pool.Stat()
	return stat, nil
}