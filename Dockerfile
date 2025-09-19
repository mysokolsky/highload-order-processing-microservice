# ======= Этап 1: Сборка приложения =======
FROM golang:1.23.3 AS builder

# Устанавливаем wget для healthcheck
RUN apt-get update && apt-get install -y wget && rm -rf /var/lib/apt/lists/*

# Рабочая директория внутри контейнера
WORKDIR /app

# Копируем файлы go.mod и go.sum отдельно для кеширования зависимостей
COPY go.mod go.sum ./

# Загружаем зависимости заранее
RUN go mod download

# Копируем весь исходный код приложения
COPY . .

# Собираем статически слинкованный бинарник "server"
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/app

# Собираем статически слинкованный бинарник "generator" для создания потока сообщений в кафку
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o generator ./cmd/generator


# ======= Этап 2: Минимальный образ для запуска =======
FROM alpine:3.21.0

# Устанавливаем ca-certificates для HTTPS запросов и wget для healthcheck
RUN apk --no-cache add ca-certificates wget

# Рабочая директория внутри контейнера
WORKDIR /app

# Создаём непривилегированного пользователя и группу
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Копируем готовый бинарник из стадии сборки
COPY --from=builder /app/server .

# Копируем готовый бинарник из стадии сборки
COPY --from=builder /app/generator .

# Копируем статические файлы (веб-интерфейс)
COPY --from=builder /app/static ./static

# Меняем владельца файлов на созданного пользователя
RUN chown -R appuser:appgroup /app

# Переключаемся на непривилегированного пользователя
USER appuser

# EXPOSE — порт приложения
EXPOSE 8081

# Добавляем health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8081/health || exit 1

# Команда по умолчанию
CMD ["./server"]