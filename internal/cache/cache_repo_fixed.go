package cache

import (
	"context"
	"errors"
	"time"

	"demo-service/internal/orders"
	lru "github.com/hashicorp/golang-lru/v2"
)

// Cache представляет кеш заказов
type Cache struct {
	size uint
	*lru.Cache[string, *orders.Order]
}

// Size возвращает максимальный размер кеша
func (c *Cache) Size() uint {
	return c.size
}

// newCache создает новый кеш
func newCache(size int) (*Cache, error) {
	if size <= 0 {
		return nil, errors.New("cache size must be positive")
	}

	c, err := lru.New[string, *orders.Order](size)
	if err != nil {
		return nil, err
	}

	return &Cache{
		size:  uint(size),
		Cache: c,
	}, nil
}

// CacheRepo реализует OrderRepository с кешированием
type CacheRepo struct {
	cache          *Cache
	next           orders.OrderRepository // ссылка на интерфейс (обычно PostgresRepo)
	updateOrdersCh chan updateOrderTime
}

// updateOrderTime структура для асинхронного обновления last_activity
type updateOrderTime struct {
	UID string
	TS  time.Time
}

// NewCacheRepo создает новый репозиторий с кешем
func NewCacheRepo(cacheSize int, nextRepo orders.OrderRepository) (*CacheRepo, error) {
	cache, err := newCache(cacheSize)
	if err != nil {
		return nil, err
	}

	repo := &CacheRepo{
		cache:          cache,
		next:           nextRepo,
		updateOrdersCh: make(chan updateOrderTime, 100), // буферизованный канал
	}

	// Запускаем горутину для асинхронного обновления last_activity
	go repo.processLastActivityUpdates()

	return repo, nil
}

// UpsertOrder создает или обновляет заказ
func (cr *CacheRepo) UpsertOrder(ctx context.Context, order *orders.Order) error {
	// Сначала вставляем/обновляем в базе (через next)
	if err := cr.next.UpsertOrder(ctx, order); err != nil {
		return err
	}

	// Добавляем в кеш
	cr.cache.Add(order.OrderUID, order)
	return nil
}

// GetOrder получает заказ (сначала из кеша, потом из базы)
func (cr *CacheRepo) GetOrder(ctx context.Context, orderUID string) (*orders.Order, error) {
	// 1) Пробуем кеш
	if order, ok := cr.cache.Get(orderUID); ok {
		// Отправляем в канал для асинхронного обновления last_activity
		select {
		case cr.updateOrdersCh <- updateOrderTime{UID: orderUID, TS: time.Now()}:
		default:
			// Канал переполнен, пропускаем обновление
			// В реальном приложении здесь можно логировать предупреждение
		}
		return order, nil
	}

	// 2) Если нет в кеше → идем в базу
	order, err := cr.next.GetOrder(ctx, orderUID)
	if err != nil {
		return nil, err
	}

	// Кладем найденное в кеш
	cr.cache.Add(orderUID, order)
	return order, nil
}

// UpdateOrder обновляет заказ
func (cr *CacheRepo) UpdateOrder(ctx context.Context, order *orders.Order) error {
	// Обновляем в базе
	if err := cr.next.UpdateOrder(ctx, order); err != nil {
		return err
	}

	// Обновляем в кеше
	cr.cache.Add(order.OrderUID, order)
	return nil
}

// GetLatestOrders получает последние заказы (из базы)
func (cr *CacheRepo) GetLatestOrders(ctx context.Context, limit int) ([]*orders.Order, error) {
	return cr.next.GetLatestOrders(ctx, limit)
}

// UpdateLastActivity обновляет время последнего обращения
func (cr *CacheRepo) UpdateLastActivity(ctx context.Context, orderUID string) error {
	return cr.next.UpdateLastActivity(ctx, orderUID)
}

// OrderExists проверяет существование заказа
func (cr *CacheRepo) OrderExists(ctx context.Context, orderUID string) (bool, error) {
	// Сначала проверяем кеш
	if cr.cache.Contains(orderUID) {
		return true, nil
	}
	// Если нет в кеше, проверяем в базе
	return cr.next.OrderExists(ctx, orderUID)
}

// PreloadCache загружает данные из базы в кеш
func (cr *CacheRepo) PreloadCache(ctx context.Context, limit int) error {
	orders, err := cr.next.GetLatestOrders(ctx, limit)
	if err != nil {
		return err
	}

	for _, order := range orders {
		cr.cache.Add(order.OrderUID, order)
	}

	return nil
}

// processLastActivityUpdates обрабатывает асинхронные обновления last_activity
func (cr *CacheRepo) processLastActivityUpdates() {
	for update := range cr.updateOrdersCh {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		if err := cr.next.UpdateLastActivity(ctx, update.UID); err != nil {
			// В реальном приложении здесь был бы логгер
			// log.Warn("Failed to update last_activity", "uid", update.UID, "error", err)
		}

		cancel()
	}
}

// Close закрывает каналы и освобождает ресурсы
func (cr *CacheRepo) Close() {
	close(cr.updateOrdersCh)
}
