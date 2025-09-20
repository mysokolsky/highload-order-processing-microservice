.PHONY: db_backup dev_setup lint fmt kafka_read_messages kafka_send_test kafka_create_topic kafka_topics db_connect run_local run_in_docker clean build help migrate_up migrate_down migrate_create migrate_status generate_test_data logs restart_app health 

# Переменные
DOCKER_COMPOSE_FILE := docker-compose.yml
APP_NAME := demo-service
BINARY_NAME := server

# По умолчанию - показать справку
help:
	@echo "Доступные команды:"
	@echo "  run_local      - Запуск сервера локально, а остальное в контейнерах (PostgreSQL + Kafka в Docker)"
	@echo "  run_in_docker  - Запуск всего в Docker контейнерах"
	@echo "  clean          - Удаление контейнеров"
	@echo "  erase          - Удаление контейнеров и volumes"
	@echo "  build          - Сборка только локального сервера"
	@echo "  generator      - Отправка заказов в Кафку"
	@echo "  tests          - Запуск тестов"
	@echo "  restart        - Перезапуск сервера"
	@echo "  health         - Проверка жизни контейнеров"
	@echo "  db_connect     - Подключение к контейнеру БД"


# Локальный запуск: приложение локально, инфраструктура в Docker
run_local: clean
	@echo "Запуск в Docker (PostgreSQL + Kafka)..."
	docker-compose up postgres migrate kafka
	@echo "Ожидание готовности базы данных..."
	@sleep 10
	@echo "Сборка приложения..."
	go build -o $(BINARY_NAME) ./cmd/app
	@echo "Запуск приложения локально..."
	./$(BINARY_NAME)

# Полный запуск в Docker
run_in_docker: clean
	@echo "Запуск всего в Docker контейнерах..."
	docker-compose up --build
	@echo "Все сервисы запущены!"
	docker compose stop
	docker compose start postgres kafka kafka-ui
	docker compose run server
	docker compose run generator
	@echo "Веб-интерфейс: http://localhost:8081"
	@echo "Kafka UI: http://localhost:8080"
	docker-compose logs -f server

# Очистка
clean:
	@echo "Остановка и удаление контейнеров..."
	docker-compose down -v --remove-orphans

# Очистка
erase:
	@echo "Удаление контейнеров и volumes..."
	docker-compose down -v --remove-orphans
	@echo "Удаление файлов..."
	rm -f $(BINARY_NAME)

# Сборка приложения
build:
	@echo "🔧 Сборка приложения..."
	go build -o $(BINARY_NAME) ./cmd/app

# Генерация заказов в Kafka
generator:
	@echo "Отправляем заказы в Кафку..."
	go run ./cmd/generator

# Мониторинг логов
logs:
	docker-compose logs -f

# Перезапуск только приложения
restart:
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

# Запуск тестов
tests:
	@echo "🧪 Запуск тестов..."
	go test -v ./...


# Загрузка переменных окружения и команды по умолчанию
include .env
export

# # Подключение тестов
# include ./tests.mk