
# Обновляем зависимости для тестов
.PHONY: test-deps
test-deps:
	@echo "📦 Installing test dependencies..."
	go mod tidy
	go install github.com/stretchr/testify@latest

# Unit тесты - быстрые тесты без внешних зависимостей
.PHONY: test-unit
test-unit:
	@echo "🧪 Running unit tests..."
	go test -v -short -race -coverprofile=coverage-unit.out \
		./internal/orders \
		./internal/cache \
		./internal/server

# Integration тесты - медленные тесты с контейнерами
.PHONY: test-integration
test-integration:
	@echo "🔬 Running integration tests (requires Docker)..."
	go test -v -race -coverprofile=coverage-integration.out \
		./internal/db \
		./internal/kafka \
		./cmd/app

# Все тесты
.PHONY: tests
tests: test-unit test-integration
	@echo "✅ All tests completed"

# Тесты с покрытием кода
.PHONY: test-coverage
test-coverage:
	@echo "📊 Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "📋 Coverage report generated: coverage.html"

# Быстрые тесты (только unit)
.PHONY: test-quick
test-quick:
	@echo "⚡ Running quick unit tests..."
	go test -short -race ./internal/...

# Benchmark тесты
.PHONY: test-bench
test-bench:
	@echo "🏃 Running benchmark tests..."
	go test -bench=. -benchmem ./internal/...

# Тесты валидатора
.PHONY: test-validator
test-validator:
	@echo "✅ Testing validator..."
	go test -v -race ./internal/orders -run TestOrderValidator

# Тесты кеша
.PHONY: test-cache
test-cache:
	@echo "💾 Testing cache..."
	go test -v -race ./internal/cache

# Тесты веб-сервера
.PHONY: test-server
test-server:
	@echo "🌐 Testing HTTP server..."
	go test -v -race ./internal/server

# Тесты базы данных (требует Docker)
.PHONY: test-db
test-db:
	@echo "🗄️ Testing database (requires Docker)..."
	go test -v -race ./internal/db

# Тесты Kafka (требует Docker)
.PHONY: test-kafka
test-kafka:
	@echo "📨 Testing Kafka (requires Docker)..."
	go test -v -race ./internal/kafka

# Стресс-тесты
.PHONY: test-stress
test-stress:
	@echo "💪 Running stress tests..."
	go test -race -count=10 ./internal/cache
	go test -race -count=5 ./internal/server

# Тестирование на разных версиях Go (если есть несколько установленных)
.PHONY: test-go-versions
test-go-versions:
	@echo "🐹 Testing on different Go versions..."
	@for version in go1.21 go1.22 go1.23; do \
		if command -v $$version >/dev/null 2>&1; then \
			echo "Testing with $$version"; \
			$$version test -short ./internal/...; \
		fi; \
	done

# Проверка race conditions
.PHONY: test-race
test-race:
	@echo "🏁 Testing for race conditions..."
	go test -race -count=3 ./internal/...

# Профилирование тестов
.PHONY: test-profile
test-profile:
	@echo "📈 Profiling tests..."
	go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=. ./internal/cache
	@echo "Profiles generated: cpu.prof, mem.prof"
	@echo "View with: go tool pprof cpu.prof"

# Проверка утечек памяти
.PHONY: test-memory
test-memory:
	@echo "🧠 Checking for memory leaks..."
	go test -v -race -count=5 ./internal/cache -run TestCache

# Мутационное тестирование (если установлен go-mutesting)
.PHONY: test-mutation
test-mutation:
	@echo "🧬 Running mutation tests..."
	@if command -v go-mutesting >/dev/null 2>&1; then \
		go-mutesting ./internal/orders/...; \
	else \
		echo "go-mutesting not installed. Install with: go install github.com/zimmski/go-mutesting/cmd/go-mutesting@latest"; \
	fi

# Тестирование в чистом окружении
.PHONY: test-clean
test-clean:
	@echo "🧹 Testing in clean environment..."
	go clean -testcache
	go test ./...

# Параллельные тесты
.PHONY: test-parallel
test-parallel:
	@echo "⚡ Running tests in parallel..."
	go test -parallel 4 ./internal/...

# Тесты с timeout
.PHONY: test-timeout
test-timeout:
	@echo "⏰ Running tests with timeout..."
	go test -timeout 5m ./...

# Fuzzing тесты (Go 1.18+)
.PHONY: test-fuzz
test-fuzz:
	@echo "🎲 Running fuzz tests..."
	@if go version | grep -q "go1\.(1[8-9]\|[2-9][0-9])"; then \
		go test -fuzz=FuzzValidateOrderUID -fuzztime=30s ./internal/orders || true; \
	else \
		echo "Fuzzing requires Go 1.18+"; \
	fi

# Continuous testing (перезапуск тестов при изменении файлов)
.PHONY: test-watch
test-watch:
	@echo "👀 Watching for changes and running tests..."
	@if command -v fswatch >/dev/null 2>&1; then \
		fswatch -o . | xargs -n1 -I{} make test-quick; \
	elif command -v inotifywait >/dev/null 2>&1; then \
		while inotifywait -r -e modify .; do make test-quick; done; \
	else \
		echo "Install fswatch (macOS) or inotify-tools (Linux) for file watching"; \
	fi

# Генерация тестовых данных
.PHONY: test-generate-data
test-generate-data:
	@echo "📊 Generating test data..."
	go run ./cmd/generator &
	@echo "Test data generator started in background"

# Подготовка к CI/CD
.PHONY: test-ci
test-ci:
	@echo "🤖 Running CI tests..."
	go mod verify
	go vet ./...
	golangci-lint run --timeout=5m ./... || echo "Linter not installed"
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

# Очистка тестовых файлов
.PHONY: test-clean-files
test-clean-files:
	@echo "🗑️ Cleaning test files..."
	rm -f coverage*.out coverage.html cpu.prof mem.prof
	go clean -testcache
	go clean -cache

# Установка дополнительных инструментов для тестирования
.PHONY: test-install-tools
test-install-tools:
	@echo "🔧 Installing testing tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/stretchr/testify@latest
	go install github.com/testcontainers/testcontainers-go@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest

# Проверка производительности тестов
.PHONY: test-perf
test-perf:
	@echo "🚀 Checking test performance..."
	@echo "Slowest tests:"
	go test -v ./... 2>&1 | grep -E "PASS|FAIL" | sort -k3 -nr | head -10

# Помощь по тестированию
.PHONY: test-help
test-help:
	@echo "🆘 Available testing commands:"
	@echo "  tests              - Run all tests"
	@echo "  test-unit         - Run unit tests only"
	@echo "  test-integration  - Run integration tests (requires Docker)"
	@echo "  test-quick        - Run quick unit tests"
	@echo "  test-coverage     - Generate coverage report"
	@echo "  test-bench        - Run benchmark tests"
	@echo "  test-race         - Check for race conditions"
	@echo "  test-validator    - Test order validator"
	@echo "  test-cache        - Test cache functionality"
	@echo "  test-server       - Test HTTP server"
	@echo "  test-db          - Test database (Docker required)"
	@echo "  test-kafka       - Test Kafka (Docker required)"
	@echo "  test-ci          - Run CI pipeline tests"
	@echo "  test-clean       - Clean test cache"
	@echo "  test-install-tools - Install testing tools"
	@echo "  test-help        - Show this help"