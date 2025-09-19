package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"demo-service/internal/cache"
	"demo-service/internal/config"
	"demo-service/internal/db"
	"demo-service/internal/kafka"
	"demo-service/internal/orders"
	"demo-service/internal/server"
)

func main() {
	// Парсим флаги командной строки
	var (
		nocache    = flag.Bool("nocache", false, "запуск без кеша")
		cacheSize  = flag.Int("cache", 0, "размер кеша (0 = размер по умолчанию)")
		emptycache = flag.Bool("emptycache", false, "запуск с пустым кешем")
	)
	flag.Parse()

	// Загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Валидируем конфигурацию
	if err := cfg.Validate(); err != nil {
		fmt.Printf("Invalid config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Starting demo-service with config: %s\n", cfg.String())

	// Применяем флаги командной строки
	if *cacheSize > 0 {
		cfg.CacheSize = *cacheSize
	}

	// Создаем контекст для graceful shutdown
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Подключаемся к базе данных
	dbConfig := db.Config{
		URL:               cfg.DatabaseURL,
		MaxConnections:    cfg.DBMaxConnections,
		MinConnections:    cfg.DBMinConnections,
		MaxConnectionLife: cfg.DBMaxConnectionLife,
		MaxConnectionIdle: cfg.DBMaxConnectionIdle,
	}

	pool, err := db.Connect(ctx, dbConfig)
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close(pool)

	fmt.Println("✅ Connected to PostgreSQL")

	// Проверяем здоровье базы данных
	if err := db.HealthCheck(ctx, pool); err != nil {
		fmt.Printf("Database health check failed: %v\n", err)
		os.Exit(1)
	}

	// Создаем базовый репозиторий
	postgresRepo := db.NewPostgresRepo(pool)

	// Создаем репозиторий (с кешем или без)
	var orderRepo orders.OrderRepository = postgresRepo

	if *nocache {
		fmt.Println("🚫 Cache disabled")
	} else {
		fmt.Printf("💾 Initializing LRU cache with size: %d\n", cfg.CacheSize)

		cacheRepo, err := cache.NewCacheRepo(cfg.CacheSize, postgresRepo)
		if err != nil {
			fmt.Printf("Failed to create cache: %v\n", err)
			fmt.Println("⚠️ Running without cache")
		} else {
			orderRepo = cacheRepo
			defer cacheRepo.Close()

			// Предварительная загрузка кеша (если не указан флаг emptycache)
			if !*emptycache {
				fmt.Println("🔄 Pre-loading cache from database...")
				if err := cacheRepo.PreloadCache(ctx, cfg.CacheSize); err != nil {
					fmt.Printf("Warning: failed to preload cache: %v\n", err)
				} else {
					fmt.Println("✅ Cache pre-loaded from database")
				}
			}
		}
	}

	// Создаем Kafka consumer
	fmt.Println("🔌 Connecting to Kafka...")

	kafkaConfig := kafka.ConsumerConfig{
		Brokers:  cfg.KafkaBrokers,
		Topic:    cfg.KafkaTopic,
		GroupID:  cfg.KafkaGroupID,
		MinBytes: 1,
		MaxBytes: 10e6, // 10MB
	}

	consumer := kafka.NewConsumer(kafkaConfig)

	// Создаем валидатор заказов
	validator := orders.NewValidator()

	// Запускаем обработку Kafka в отдельной горутине
	go func() {
		consumer.Start(ctx)

		fmt.Printf("✅ Kafka consumer started (topic: %s, group: %s)\n", cfg.KafkaTopic, cfg.KafkaGroupID)

		for {
			select {
			case <-ctx.Done():
				return
			case orderData := <-consumer.Orders():
				if err := processOrder(ctx, orderData, validator, orderRepo); err != nil {
					fmt.Printf("❌ Failed to process order: %v\n", err)
				}
			case err := <-consumer.Errors():
				if err != nil {
					fmt.Printf("⚠️ Kafka error: %v\n", err)
				}
			}
		}
	}()

	// Создаем HTTP сервер
	serverConfig := server.Config{
		Port:         cfg.AppPort,
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
		IdleTimeout:  cfg.HTTPIdleTimeout,
	}

	httpServer := server.NewServer(serverConfig, orderRepo)

	// Запускаем HTTP сервер в отдельной горутине
	go func() {
		if err := httpServer.Start(); err != nil {
			fmt.Printf("❌ HTTP server error: %v\n", err)
		}
	}()

	fmt.Printf("🚀 HTTP server started on port %s\n", cfg.AppPort)
	fmt.Printf("🌐 Web interface: http://localhost:%s\n", cfg.AppPort)
	fmt.Printf("📡 API endpoint: http://localhost:%s/order/{order_uid}\n", cfg.AppPort)

	// Ожидаем сигнал для завершения
	<-ctx.Done()

	fmt.Println("\n🛑 Shutting down gracefully...")

	// Создаем контекст с таймаутом для graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdownCancel()

	// Останавливаем Kafka consumer
	if err := consumer.Stop(); err != nil {
		fmt.Printf("⚠️ Error stopping Kafka consumer: %v\n", err)
	}

	// Останавливаем HTTP сервер
	if err := httpServer.Stop(shutdownCtx); err != nil {
		fmt.Printf("⚠️ Error stopping HTTP server: %v\n", err)
	}

	fmt.Println("✅ Application stopped")
}

// processOrder обрабатывает заказ из Kafka
func processOrder(ctx context.Context, orderData []byte, validator *orders.OrderValidator, repo orders.OrderRepository) error {
	// Парсим JSON
	var order orders.Order
	if err := json.Unmarshal(orderData, &order); err != nil {
		return fmt.Errorf("failed to unmarshal order: %w", err)
	}

	// Валидируем заказ
	if err := validator.ValidateOrder(&order); err != nil {
		return fmt.Errorf("order validation failed: %w", err)
	}

	// Проверяем, не существует ли уже заказ
	exists, err := repo.OrderExists(ctx, order.OrderUID)
	if err != nil {
		return fmt.Errorf("failed to check order existence: %w", err)
	}

	if exists {
		fmt.Printf("ℹ️ Order %s already exists, updating\n", order.OrderUID)
		if err := repo.UpdateOrder(ctx, &order); err != nil {
			return fmt.Errorf("failed to update order: %w", err)
		}
	} else {
		if err := repo.UpsertOrder(ctx, &order); err != nil {
			return fmt.Errorf("failed to save order to database: %w", err)
		}
	}

	fmt.Printf("✅ Processed order: %s\n", order.OrderUID)
	return nil
}
