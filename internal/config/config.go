package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"os"
	"strconv"
	"time"
)

// Config содержит конфигурацию приложения
type Config struct {
	// База данных
	DatabaseURL         string
	DBMaxConnections    int
	DBMinConnections    int
	DBMaxConnectionLife time.Duration
	DBMaxConnectionIdle time.Duration

	// Kafka
	KafkaBrokers []string
	KafkaTopic   string
	KafkaGroupID string

	// HTTP сервер
	AppPort          string
	HTTPReadTimeout  time.Duration
	HTTPWriteTimeout time.Duration
	HTTPIdleTimeout  time.Duration
	ShutdownTimeout  time.Duration

	// Кеш
	CacheSize int

	// Общие настройки
	DevMode  bool
	LogLevel string
}

// Load загружает конфигурацию из переменных окружения
func Load() (*Config, error) {

	// Загрузка переменных окружения из файла .env и других если есть
	if err := godotenv.Load(); err != nil {
		fmt.Println("Файл .env не найден, используем только системные переменные")
	}

	config := &Config{
		DatabaseURL:  getEnv("DB_URL", "postgres://iamuser:easyentry@localhost:5432/my_postgres_db?sslmode=disable"),
		AppPort:      getEnv("APP_PORT", "8081"),
		KafkaTopic:   getEnv("KAFKA_TOPIC", "orders"),
		KafkaGroupID: getEnv("KAFKA_GROUP_ID", "order-processor"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
	}

	// Kafka brokers
	kafkaBrokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	config.KafkaBrokers = []string{kafkaBrokers}

	// Размер кеша
	var err error
	config.CacheSize, err = strconv.Atoi(getEnv("CACHE_SIZE", "1000"))
	if err != nil {
		return nil, fmt.Errorf("invalid CACHE_SIZE: %w", err)
	}

	// Настройки базы данных
	config.DBMaxConnections, err = strconv.Atoi(getEnv("DB_MAX_CONNECTIONS", "25"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_MAX_CONNECTIONS: %w", err)
	}

	config.DBMinConnections, err = strconv.Atoi(getEnv("DB_MIN_CONNECTIONS", "5"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_MIN_CONNECTIONS: %w", err)
	}

	config.DBMaxConnectionLife, err = time.ParseDuration(getEnv("DB_MAX_CONNECTION_LIFETIME", "5m"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_MAX_CONNECTION_LIFETIME: %w", err)
	}

	config.DBMaxConnectionIdle, err = time.ParseDuration(getEnv("DB_MAX_CONNECTION_IDLE_TIME", "30s"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_MAX_CONNECTION_IDLE_TIME: %w", err)
	}

	// Настройки HTTP сервера
	config.HTTPReadTimeout, err = time.ParseDuration(getEnv("HTTP_READ_TIMEOUT", "30s"))
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP_READ_TIMEOUT: %w", err)
	}

	config.HTTPWriteTimeout, err = time.ParseDuration(getEnv("HTTP_WRITE_TIMEOUT", "30s"))
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP_WRITE_TIMEOUT: %w", err)
	}

	config.HTTPIdleTimeout, err = time.ParseDuration(getEnv("HTTP_IDLE_TIMEOUT", "60s"))
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP_IDLE_TIMEOUT: %w", err)
	}

	config.ShutdownTimeout, err = time.ParseDuration(getEnv("SHUTDOWN_TIMEOUT", "30s"))
	if err != nil {
		return nil, fmt.Errorf("invalid SHUTDOWN_TIMEOUT: %w", err)
	}

	// DevMode
	config.DevMode = getEnv("DEV_MODE", "false") == "true"

	return config, nil
}

// getEnv получает переменную окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	fmt.Printf("%s: ЛАЖА!!!!!!!\n", key)
	return defaultValue
}

// Validate проверяет корректность конфигурации
func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("database URL is required")
	}

	if c.CacheSize <= 0 {
		return fmt.Errorf("cache size must be positive")
	}

	if c.DBMaxConnections <= 0 {
		return fmt.Errorf("DB max connections must be positive")
	}

	if c.DBMinConnections <= 0 {
		return fmt.Errorf("DB min connections must be positive")
	}

	if c.DBMinConnections > c.DBMaxConnections {
		return fmt.Errorf("DB min connections cannot be greater than max connections")
	}

	if len(c.KafkaBrokers) == 0 {
		return fmt.Errorf("at least one Kafka broker is required")
	}

	if c.KafkaTopic == "" {
		return fmt.Errorf("Kafka topic is required")
	}

	if c.KafkaGroupID == "" {
		return fmt.Errorf("Kafka group ID is required")
	}

	return nil
}

// String возвращает строковое представление конфигурации (без секретов)
func (c *Config) String() string {
	return fmt.Sprintf("Config{AppPort:%s, CacheSize:%d, KafkaTopic:%s, KafkaGroupID:%s, DevMode:%t}",
		c.AppPort, c.CacheSize, c.KafkaTopic, c.KafkaGroupID, c.DevMode)
}
