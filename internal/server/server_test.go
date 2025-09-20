package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"demo-service/internal/orders"
)

// MockOrderRepository for testing
type MockOrderRepository struct {
	mock.Mock
}

func (m *MockOrderRepository) UpsertOrder(ctx context.Context, order *orders.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockOrderRepository) GetOrder(ctx context.Context, orderUID string) (*orders.Order, error) {
	args := m.Called(ctx, orderUID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*orders.Order), args.Error(1)
}

func (m *MockOrderRepository) UpdateOrder(ctx context.Context, order *orders.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockOrderRepository) GetLatestOrders(ctx context.Context, limit int) ([]*orders.Order, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*orders.Order), args.Error(1)
}

func (m *MockOrderRepository) UpdateLastActivity(ctx context.Context, orderUID string) error {
	args := m.Called(ctx, orderUID)
	return args.Error(0)
}

func (m *MockOrderRepository) OrderExists(ctx context.Context, orderUID string) (bool, error) {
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

func setupTestServer(mockRepo *MockOrderRepository) *Server {
	config := Config{
		Port:         "8080",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return NewServer(config, mockRepo)
}

func TestServer_GetOrder_Success(t *testing.T) {
	mockRepo := &MockOrderRepository{}
	server := setupTestServer(mockRepo)

	order := createTestOrder("test123")
	mockRepo.On("GetOrder", mock.Anything, "test123").Return(order, nil)

	req := httptest.NewRequest(http.MethodGet, "/order/test123", nil)
	w := httptest.NewRecorder()

	// Setup chi context
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("order_uid", "test123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	server.handleGetOrder(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var responseOrder orders.Order
	err := json.Unmarshal(w.Body.Bytes(), &responseOrder)
	require.NoError(t, err)
	assert.Equal(t, order.OrderUID, responseOrder.OrderUID)
	assert.Equal(t, order.TrackNumber, responseOrder.TrackNumber)

	mockRepo.AssertExpectations(t)
}

func TestServer_GetOrder_NotFound(t *testing.T) {
	mockRepo := &MockOrderRepository{}
	server := setupTestServer(mockRepo)

	mockRepo.On("GetOrder", mock.Anything, "notfound").Return(nil, orders.ErrOrderNotFound)

	req := httptest.NewRequest(http.MethodGet, "/order/notfound", nil)
	w := httptest.NewRecorder()

	// Setup chi context
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("order_uid", "notfound")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	server.handleGetOrder(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var errorResp ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResp)
	require.NoError(t, err)
	assert.Equal(t, "order not found", errorResp.Message)
	assert.Equal(t, http.StatusNotFound, errorResp.Code)

	mockRepo.AssertExpectations(t)
}

func TestServer_GetOrder_InvalidUID(t *testing.T) {
	mockRepo := &MockOrderRepository{}
	server := setupTestServer(mockRepo)

	tests := []struct {
		name     string
		orderUID string
	}{
		// {"empty", ""},
		{"invalid_chars", "TEST123"},          // uppercase not allowed
		{"too_long", strings.Repeat("a", 33)}, // > 32 chars
		{"special_chars", "test@123"},         // @ not allowed
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/order/"+tt.orderUID, nil)
			w := httptest.NewRecorder()

			// Setup chi context
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("order_uid", tt.orderUID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			server.handleGetOrder(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)

			var errorResp ErrorResponse
			err := json.Unmarshal(w.Body.Bytes(), &errorResp)
			require.NoError(t, err)
			assert.Contains(t, errorResp.Message, "invalid")
		})
	}

	// Repository should not be called for invalid UIDs
	mockRepo.AssertNotCalled(t, "GetOrder")
}

func TestServer_GetOrder_InternalError(t *testing.T) {
	mockRepo := &MockOrderRepository{}
	server := setupTestServer(mockRepo)

	mockRepo.On("GetOrder", mock.Anything, "test123").Return(nil, assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/order/test123", nil)
	w := httptest.NewRecorder()

	// Setup chi context
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("order_uid", "test123")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	server.handleGetOrder(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var errorResp ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResp)
	require.NoError(t, err)
	assert.Equal(t, "internal server error", errorResp.Message)

	mockRepo.AssertExpectations(t)
}

func TestServer_HandleIndex(t *testing.T) {
	mockRepo := &MockOrderRepository{}
	server := setupTestServer(mockRepo)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	server.handleIndex(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/html; charset=utf-8", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Body.String(), "Поиск заказов")
	assert.Contains(t, w.Body.String(), "order_uid")
}

func TestServer_HandleStats(t *testing.T) {
	mockRepo := &MockOrderRepository{}
	server := setupTestServer(mockRepo)

	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	w := httptest.NewRecorder()

	server.handleStats(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var statsResp StatsResponse
	err := json.Unmarshal(w.Body.Bytes(), &statsResp)
	require.NoError(t, err)
	assert.Equal(t, "Service is running", statsResp.Message)
}

// func TestServer_HealthCheck(t *testing.T) {
// 	mockRepo := &MockOrderRepository{}
// 	server := setupTestServer(mockRepo)

// 	req := httptest.NewRequest(http.MethodGet, "/health", nil)
// 	w := httptest.NewRecorder()

// 	server.router.ServeHTTP(w, req)

// 	assert.Equal(t, http.StatusOK, w.Code)
// 	assert.Equal(t, ".\n", w.Body.String())
// }

func TestServer_CORS(t *testing.T) {
	mockRepo := &MockOrderRepository{}
	server := setupTestServer(mockRepo)

	req := httptest.NewRequest(http.MethodOptions, "/order/test123", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()

	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "GET")
}

func TestIsValidOrderUID(t *testing.T) {
	tests := []struct {
		name     string
		orderUID string
		expected bool
	}{
		{"valid_lowercase_numbers", "abc123def456", true},
		{"valid_min_length", "a", true},
		{"valid_max_length", strings.Repeat("a", 32), true},
		{"empty", "", false},
		{"too_long", strings.Repeat("a", 33), false},
		{"uppercase", "ABC123", false},
		{"special_chars", "abc@123", false},
		{"spaces", "abc 123", false},
		{"unicode", "абв123", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidOrderUID(tt.orderUID)
			assert.Equal(t, tt.expected, result)
		})
	}
}
