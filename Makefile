.PHONY: db_backup dev_setup lint fmt kafka_read_messages kafka_send_test kafka_create_topic kafka_topics db_connect run_local run_in_docker clean build test help migrate_up migrate_down migrate_create migrate_status generate_test_data logs restart_app health 

# Переменные
DOCKER_COMPOSE_FILE := docker-compose.yml
APP_NAME := demo-service
BINARY_NAME := server

# По умолчанию - показать справку
help:
	@echo "Доступные команды:"
	@echo "  run_local      - Запуск приложения локально (PostgreSQL + Kafka в Docker)"
	@echo "  run_in_docker  - Запуск всего в Docker контейнерах"
	@echo "  clean          - Очистка контейнеров и volumes"
	@echo "  build          - Сборка приложения"
	@echo "  test           - Запуск тестов"
	@echo "  migrate_up     - Применение миграций"
	@echo "  migrate_down   - Откат миграций"

# Локальный запуск: приложение локально, инфраструктура в Docker
run_local: clean
	@echo "🚀 Запуск инфраструктуры в Docker (PostgreSQL + Kafka)..."
	docker-compose up -d postgres kafka migrate
	@echo "⏳ Ожидание готовности базы данных..."
	@sleep 10
	@echo "🔧 Сборка приложения..."
	go build -o $(BINARY_NAME) ./cmd/app
	@echo "🏃 Запуск приложения локально..."
	./$(BINARY_NAME)

# Полный запуск в Docker
run_in_docker: clean
	@echo "🚀 Запуск всего в Docker контейнерах..."
	docker-compose up --build
	@echo "✅ Все сервисы запущены!"
	@echo "🌐 Веб-интерфейс: http://localhost:8081"
	@echo "📊 Kafka UI: http://localhost:8080"
	docker-compose logs -f server

# Очистка
clean:
	@echo "🧹 Остановка и удаление контейнеров..."
	docker-compose down -v --remove-orphans
	@echo "🗑️ Удаление бинарных файлов..."
	rm -f $(BINARY_NAME)

# Сборка приложения
build:
	@echo "🔧 Сборка приложения..."
	go build -o $(BINARY_NAME) ./cmd/app

# Запуск тестов
test:
	@echo "🧪 Запуск тестов..."
	go test -v ./...

# Применение миграций
migrate_up:
	@echo "⬆️ Применение миграций..."
	migrate -path ./migrations -database "$$DB_URL" up

# Откат миграций
migrate_down:
	@echo "⬇️ Откат миграций..."
	migrate -path ./migrations -database "$$DB_URL" down

# Создание новой миграции
migrate_create:
	@if [ -z "$(name)" ]; then \
		echo "❌ Необходимо указать имя миграции: make migrate_create name=create_users"; \
		exit 1; \
	fi
	@echo "📝 Создание миграции $(name)..."
	migrate create -ext sql -dir ./migrations $(name)

# Показать статус миграций
migrate_status:
	@echo "📋 Статус миграций..."
	migrate -path ./migrations -database "$$DB_URL" version

# Генерация тестовых данных для Kafka
generate_test_data:
	@echo "📦 Генерация тестовых данных..."
	go run ./cmd/generator

# Мониторинг логов
logs:
	docker-compose logs -f

# Перезапуск только приложения
restart_app:
	docker-compose restart server
	docker-compose logs -f server

# Проверка здоровья сервисов
health:
	@echo "🏥 Проверка здоровья сервисов..."
	@echo "PostgreSQL:"
	@docker-compose exec postgres pg_isready -U $$POSTGRES_USER -d $$POSTGRES_DB || echo "❌ PostgreSQL недоступен"
	@echo "Kafka:"
	@docker-compose exec kafka kafka-topics --bootstrap-server localhost:9092 --list || echo "❌ Kafka недоступен"
	@echo "Приложение:"
	@curl -f http://localhost:8081/health || echo "❌ Приложение недоступно"

# Подключение к базе данных
db_connect:
	docker-compose exec postgres psql -U $$POSTGRES_USER -d $$POSTGRES_DB

# Просмотр топиков Kafka
kafka_topics:
	docker-compose exec kafka kafka-topics --bootstrap-server localhost:9092 --list

# Создание топика для заказов
kafka_create_topic:
	docker-compose exec kafka kafka-topics --bootstrap-server localhost:9092 --create --topic orders --partitions 3 --replication-factor 1

# Отправка тестового сообщения в Kafka
kafka_send_test:
	@echo '{"order_uid":"test123","track_number":"TESTTRACK","entry":"TEST","delivery":{"name":"Test User","phone":"+1234567890","city":"Test City","address":"Test Address","region":"Test Region"},"payment":{"transaction":"test123","currency":"USD","provider":"test","amount":100,"payment_dt":1637907727,"bank":"test","delivery_cost":50,"goods_total":50,"custom_fee":0},"items":[{"chrt_id":123,"track_number":"TESTTRACK","price":50,"name":"Test Item","sale":0,"total_price":50,"nm_id":456,"status":200}],"locale":"en","date_created":"2024-01-01T00:00:00Z"}' | \
	docker-compose exec -T kafka kafka-console-producer.sh --bootstrap-server localhost:9092 --topic orders

# Чтение сообщений из Kafka
kafka_read_messages:
	docker-compose exec kafka kafka-console-consumer --bootstrap-server localhost:9092 --topic orders --from-beginning

# Форматирование кода
fmt:
	@echo "✨ Форматирование кода..."
	go fmt ./...
	goimports -w .

# Линтинг
lint:
	@echo "🔍 Проверка кода..."
	golangci-lint run

# Установка зависимостей для разработки
dev_setup:
	@echo "🛠️ Установка инструментов для разработки..."
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Бекап базы данных
db_backup:
	@echo "💾 Создание бекапа базы данных..."
	docker-compose exec postgres pg_dump -U $$POSTGRES_USER $$POSTGRES_DB > backup_$(shell date +%Y%m%d_%H%M%S).sql

# Загрузка переменных окружения и команды по умолчанию
include .env
export