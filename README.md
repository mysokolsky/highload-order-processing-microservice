# Demo Service - Микросервис с Kafka, PostgreSQL и кешем

Демонстрационный сервис на Go для обработки данных о заказах с использованием Kafka, PostgreSQL и in-memory кеша.

## Функционал

- ✅ Получение данных заказов из Kafka
- ✅ Сохранение в PostgreSQL с транзакционной поддержкой
- ✅ In-memory кеширование (LRU) для быстрого доступа
- ✅ REST API для получения данных по order_uid
- ✅ Веб-интерфейс для поиска заказов
- ✅ Валидация входящих данных
- ✅ Восстановление кеша при перезапуске

## Архитектура

```
┌─────────────────────┐    ┌─────────────────────┐    ┌─────────────────────┐
│      Kafka          │    │   Go Service        │    │    PostgreSQL       │
│   (Producer)        │────│                     │────│                     │
│    Orders           │    │  - Consumer         │    │  - orders           │
└─────────────────────┘    │  - HTTP Server      │    │  - delivery         │
                           │  - LRU Cache        │    │  - payment          │
                           │  - Validator        │    │  - items            │
                           └─────────────────────┘    └─────────────────────┘
```

## Быстрый старт

### 1. Локальный запуск (приложение локально, DB+Kafka в Docker)

```bash
make run_local
```

### 2. Полный запуск в Docker

```bash
make run_in_docker
```

## Структура проекта

```
DEVELOP/
├── cmd/app/main.go           # Точка входа
├── internal/
│   ├── cache/                # LRU кеш
│   ├── config/               # Конфигурация
│   ├── db/                   # Подключение к PostgreSQL
│   ├── orders/               # Модели и репозиторий
│   ├── server/               # HTTP сервер и хендлеры
│   └── kafka/                # Kafka consumer
├── migrations/               # SQL миграции
├── static/                   # Веб-интерфейс
├── docker-compose.yml
└── Makefile
```

## API

### GET /order/{order_uid}
Получение заказа по ID из кеша или базы данных.

**Пример ответа:**
```json
{
  "order_uid": "b563feb7b2b84b6test",
  "track_number": "WBILMTESTTRACK",
  "entry": "WBIL",
  "delivery": {
    "name": "Test Testov",
    "phone": "+9720000000",
    "city": "Kiryat Mozkin",
    "address": "Ploshad Mira 15",
    "region": "Kraiot",
    "email": "test@gmail.com"
  },
  "payment": {
    "transaction": "b563feb7b2b84b6test",
    "currency": "USD",
    "provider": "wbpay",
    "amount": 1817,
    "payment_dt": 1637907727,
    "bank": "alpha",
    "delivery_cost": 1500,
    "goods_total": 317,
    "custom_fee": 0
  },
  "items": [
    {
      "chrt_id": 9934930,
      "track_number": "WBILMTESTTRACK",
      "price": 453,
      "name": "Mascaras",
      "sale": 30,
      "total_price": 317,
      "nm_id": 2389212,
      "brand": "Vivienne Sabo",
      "status": 202
    }
  ],
  "locale": "en",
  "date_created": "2021-11-26T06:22:19Z"
}
```

### GET /
Веб-интерфейс для поиска заказов

## Аргументы командной строки

- `--nocache` - запуск без кеша
- `--cache X` - запуск с кешем размером X записей
- `--emptycache` - запуск с пустым кешем (без предварительной загрузки)

По умолчанию: кеш на 1000 записей с предварительной загрузкой последних заказов.

## Конфигурация

Основные переменные окружения в `.env`:

```env
POSTGRES_HOST=localhost
POSTGRES_USER=iamuser
POSTGRES_PASSWORD=easyentry
POSTGRES_DB=my_postgres_db
DB_URL=postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:5432/${POSTGRES_DB}?sslmode=disable
CACHE_SIZE=1000
APP_PORT=8081
```

## Валидация данных

Все поля заказа проходят валидацию согласно бизнес-правилам:

- `order_uid` - только строчные буквы и цифры
- `track_number` - только заглавные буквы
- `delivery.phone` - формат +[код страны][номер]
- `delivery.email` - стандартный email формат
- `payment.currency` - ISO коды валют
- Автоматический расчет `goods_total` и `total_price`

## Особенности реализации

### Кеширование
- LRU алгоритм с настраиваемым размером
- Асинхронное обновление `last_activity` в БД
- Восстановление из БД при старте приложения

### Транзакции
- Все операции с БД выполняются в транзакциях
- Подтверждение сообщений Kafka только после успешного сохранения
- Обработка ошибок и откат изменений

### Производительность
- Connection pooling для PostgreSQL
- Consumer group для горизонтального масштабирования
- Индексы для быстрого поиска

## Технологии

- **Go 1.23** - основной язык
- **PostgreSQL 16** - основная база данных
- **Apache Kafka** - очередь сообщений
- **Chi** - HTTP роутер  
- **PGX** - PostgreSQL драйвер
- **Validator** - валидация данных
- **LRU Cache** - кеширование в памяти
- **Docker & Docker Compose** - контейнеризация

## Тестирование

После запуска сервиса:

1. Откройте браузер: http://localhost:8081
2. Введите order_uid для поиска
3. Проверьте API: `curl http://localhost:8081/order/b563feb7b2b84b6test`

## Мониторинг

Логи содержат информацию о:
- Получении сообщений из Kafka
- Валидации данных
- Операциях с кешем и БД
- HTTP запросах

## Лицензия

MIT License