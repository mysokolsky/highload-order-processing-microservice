package cache

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"demo-service/internal/orders"
)

// MockRepository for testing
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) UpsertOrder(ctx context.Context, order *orders.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockRepository) GetOrder(ctx context.Context, orderUID string) (*orders.Order, error) {
	args := m.Called(ctx, orderUID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*orders.Order), args.Error(1)
}

func (m *MockRepository) UpdateOrder(ctx context.Context, order *orders.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockRepository) GetLatestOrders(ctx context.Context, limit int) ([]*orders.Order, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*orders.Order), args.Error(1)
}

func (m *MockRepository) UpdateLastActivity(ctx context.Context, orderUID string) error {
	args := m.Called(ctx, orderUID)
	return args.Error(0)
}

func (m *MockRepository) OrderExists(ctx context.Context, orderUID string) (bool, error) {
	args := m.Called(ctx, orderUID)
	return args.Bool(0), args.Error(1)
}

func createTestOrder(orderUID string) *orders.Order {
	return &orders.Order{
		OrderUID:    orderUID,
		TrackNumber: "TEST123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: orders.Delivery{
			Name:    "Test User",
			Phone:   "+1234567890",
			City:    "Test City",
			Address: "Test Address",
			Region:  "Test Region",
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

func TestNewCacheRepo(t *testing.T) {
	mockRepo := &MockRepository{}
	
	cache, err := NewCacheRepo(10, mockRepo)
	require.NoError(t, err)
	require.NotNil(t, cache)
	
	assert.Equal(t, uint(10), cache.cache.Size())
	
	// Test invalid cache size
	_, err = NewCacheRepo(0, mockRepo)
	assert.Error(t, err)
	
	cache.Close() // cleanup
}

func TestCacheRepo_GetOrder_CacheHit(t *testing.T) {
	mockRepo := &MockRepository{}
	cache, err := NewCacheRepo(10, mockRepo)
	require.NoError(t, err)
	defer cache.Close()
	
	ctx := context.Background()
	order := createTestOrder("test123")
	
	// Pre-populate cache
	cache.cache.Add("test123", order)
	
	// Mock expects UpdateLastActivity to be called asynchronously
	mockRepo.On("UpdateLastActivity", mock.Anything, "test123").Return(nil)
	
	// Get from cache
	result, err := cache.GetOrder(ctx, "test123")
	require.NoError(t, err)
	assert.Equal(t, order.OrderUID, result.OrderUID)
	
	// Give time for async update
	time.Sleep(100 * time.Millisecond)
	
	// Verify UpdateLastActivity was called
	mockRepo.AssertExpectations(t)
}

func TestCacheRepo_GetOrder_CacheMiss(t *testing.T) {
	mockRepo := &MockRepository{}
	cache, err := NewCacheRepo(10, mockRepo)
	require.NoError(t, err)
	defer cache.Close()
	
	ctx := context.Background()
	order := createTestOrder("test123")
	
	// Mock database call
	mockRepo.On("GetOrder", ctx, "test123").Return(order, nil)
	
	// Get from cache (should fallback to DB)
	result, err := cache.GetOrder(ctx, "test123")
	require.NoError(t, err)
	assert.Equal(t, order.OrderUID, result.OrderUID)
	
	// Verify it was added to cache
	cachedOrder, found := cache.cache.Get("test123")
	assert.True(t, found)
	assert.Equal(t, order.OrderUID, cachedOrder.OrderUID)
	
	mockRepo.AssertExpectations(t)
}

func TestCacheRepo_GetOrder_NotFound(t *testing.T) {
	mockRepo := &MockRepository{}
	cache, err := NewCacheRepo(10, mockRepo)
	require.NoError(t, err)
	defer cache.Close()
	
	ctx := context.Background()
	
	// Mock database call returning not found
	mockRepo.On("GetOrder", ctx, "notfound").Return(nil, orders.ErrOrderNotFound)
	
	// Get from cache (should fallback to DB and return error)
	result, err := cache.GetOrder(ctx, "notfound")
	assert.Nil(t, result)
	assert.Equal(t, orders.ErrOrderNotFound, err)
	
	mockRepo.AssertExpectations(t)
}

func TestCacheRepo_UpsertOrder(t *testing.T) {
	mockRepo := &MockRepository{}
	cache, err := NewCacheRepo(10, mockRepo)
	require.NoError(t, err)
	defer cache.Close()
	
	ctx := context.Background()
	order := createTestOrder("test123")
	
	// Mock database call
	mockRepo.On("UpsertOrder", ctx, order).Return(nil)
	
	// Upsert order
	err = cache.UpsertOrder(ctx, order)
	require.NoError(t, err)
	
	// Verify it was added to cache
	cachedOrder, found := cache.cache.Get("test123")
	assert.True(t, found)
	assert.Equal(t, order.OrderUID, cachedOrder.OrderUID)
	
	mockRepo.AssertExpectations(t)
}

func TestCacheRepo_OrderExists_InCache(t *testing.T) {
	mockRepo := &MockRepository{}
	cache, err := NewCacheRepo(10, mockRepo)
	require.NoError(t, err)
	defer cache.Close()
	
	ctx := context.Background()
	order := createTestOrder("test123")
	
	// Pre-populate cache
	cache.cache.Add("test123", order)
	
	// Check existence (should find in cache without DB call)
	exists, err := cache.OrderExists(ctx, "test123")
	require.NoError(t, err)
	assert.True(t, exists)
	
	// Should not call DB
	mockRepo.AssertNotCalled(t, "OrderExists")
}

func TestCacheRepo_OrderExists_NotInCache(t *testing.T) {
	mockRepo := &MockRepository{}
	cache, err := NewCacheRepo(10, mockRepo)
	require.NoError(t, err)
	defer cache.Close()
	
	ctx := context.Background()
	
	// Mock database call
	mockRepo.On("OrderExists", ctx, "test123").Return(true, nil)
	
	// Check existence (should check DB)
	exists, err := cache.OrderExists(ctx, "test123")
	require.NoError(t, err)
	assert.True(t, exists)
	
	mockRepo.AssertExpectations(t)
}

func TestCacheRepo_PreloadCache(t *testing.T) {
	mockRepo := &MockRepository{}
	cache, err := NewCacheRepo(10, mockRepo)
	require.NoError(t, err)
	defer cache.Close()
	
	ctx := context.Background()
	orders := []*orders.Order{
		createTestOrder("order1"),
		createTestOrder("order2"),
		createTestOrder("order3"),
	}
	
	// Mock database call
	mockRepo.On("GetLatestOrders", ctx, 3).Return(orders, nil)
	
	// Preload cache
	err = cache.PreloadCache(ctx, 3)
	require.NoError(t, err)
	
	// Verify all orders are in cache
	for _, order := range orders {
		cachedOrder, found := cache.cache.Get(order.OrderUID)
		assert.True(t, found)
		assert.Equal(t, order.OrderUID, cachedOrder.OrderUID)
	}
	
	mockRepo.AssertExpectations(t)
}

func TestCache_LRUEviction(t *testing.T) {
	mockRepo := &MockRepository{}
	cache, err := NewCacheRepo(2, mockRepo) // Small cache size
	require.NoError(t, err)
	defer cache.Close()
	
	// Add 3 orders to cache (size 2)
	order1 := createTestOrder("order1")
	order2 := createTestOrder("order2")
	order3 := createTestOrder("order3")
	
	cache.cache.Add("order1", order1)
	cache.cache.Add("order2", order2)
	cache.cache.Add("order3", order3) // Should evict order1
	
	// Check LRU behavior
	_, found1 := cache.cache.Get("order1")
	_, found2 := cache.cache.Get("order2")
	_, found3 := cache.cache.Get("order3")
	
	assert.False(t, found1) // Should be evicted
	assert.True(t, found2)
	assert.True(t, found3)
}