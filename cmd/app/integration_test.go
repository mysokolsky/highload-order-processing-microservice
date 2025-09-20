package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"demo-service/internal/orders"
)

// MockOrderRepository for integration tests
type MockIntegrationRepository struct {
	mock.Mock
}

func (m *MockIntegrationRepository) UpsertOrder(ctx context.Context, order *orders.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockIntegrationRepository) GetOrder(ctx context.Context, orderUID string) (*orders.Order, error) {
	args := m.Called(ctx, orderUID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*orders.Order), args.Error(1)
}

func (m *MockIntegrationRepository) UpdateOrder(ctx context.Context, order *orders.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *MockIntegrationRepository) GetLatestOrders(ctx context.Context, limit int) ([]*orders.Order, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*orders.Order), args.Error(1)
}

func (m *MockIntegrationRepository) UpdateLastActivity(ctx context.Context, orderUID string) error {
	args := m.Called(ctx, orderUID)
	return args.Error(0)
}

func (m *MockIntegrationRepository) OrderExists(ctx context.Context, orderUID string) (bool, error) {
	args := m.Called(ctx, orderUID)
	return args.Bool(0), args.Error(1)
}

func createValidTestOrder() *orders.Order {
	return &orders.Order{
		OrderUID:    "test123abc",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: orders.Delivery{
			Name:    "John Smith",
			Phone:   "+1234567890",
			City:    "New York",
			Address: "123 Main St",
			Region:  "NY",
			Email:   stringPtr("john@example.com"),
		},
		Payment: orders.Payment{
			Transaction:  "test123abc",
			Currency:     "USD",
			Provider:     "stripe",
			Amount:       decimal.NewFromInt(100),
			PaymentDT:    time.Now().Unix(),
			DeliveryCost: decimal.NewFromInt(25),
			GoodsTotal:   decimal.NewFromInt(75),
			CustomFee:    decimal.Zero,
		},
		Items: []orders.Item{
			{
				ChrtID:      12345,
				TrackNumber: "TRACK123",
				Price:       decimal.NewFromInt(75),
				Sale:        0,
				TotalPrice:  decimal.NewFromInt(75),
				NmID:        67890,
				Status:      200,
				Name:        stringPtr("Test Item"),
				Brand:       stringPtr("Test Brand"),
			},
		},
	}
}

func stringPtr(s string) *string {
	return &s
}

func TestProcessOrder_ValidOrder(t *testing.T) {
	mockRepo := &MockIntegrationRepository{}
	validator := orders.NewValidator()
	ctx := context.Background()

	order := createValidTestOrder()
	orderData, err := json.Marshal(order)
	require.NoError(t, err)

	// Mock repository calls
	mockRepo.On("OrderExists", ctx, "test123abc").Return(false, nil)
	mockRepo.On("UpsertOrder", ctx, mock.MatchedBy(func(o *orders.Order) bool {
		return o.OrderUID == "test123abc"
	})).Return(nil)

	// Process order
	err = processOrder(ctx, orderData, validator, mockRepo)
	require.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestProcessOrder_ExistingOrder(t *testing.T) {
	mockRepo := &MockIntegrationRepository{}
	validator := orders.NewValidator()
	ctx := context.Background()

	order := createValidTestOrder()
	orderData, err := json.Marshal(order)
	require.NoError(t, err)

	// Mock repository calls for existing order
	mockRepo.On("OrderExists", ctx, "test123abc").Return(true, nil)
	mockRepo.On("UpdateOrder", ctx, mock.MatchedBy(func(o *orders.Order) bool {
		return o.OrderUID == "test123abc"
	})).Return(nil)

	// Process order
	err = processOrder(ctx, orderData, validator, mockRepo)
	require.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestProcessOrder_InvalidJSON(t *testing.T) {
	mockRepo := &MockIntegrationRepository{}
	validator := orders.NewValidator()
	ctx := context.Background()

	invalidJSON := []byte(`{"invalid": json}`)

	// Process invalid JSON
	err := processOrder(ctx, invalidJSON, validator, mockRepo)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to unmarshal order")

	// Repository should not be called
	mockRepo.AssertNotCalled(t, "UpsertOrder")
	mockRepo.AssertNotCalled(t, "UpdateOrder")
}

func TestProcessOrder_ValidationFailure(t *testing.T) {
	mockRepo := &MockIntegrationRepository{}
	validator := orders.NewValidator()
	ctx := context.Background()

	// Create invalid order (no items)
	order := createValidTestOrder()
	order.Items = []orders.Item{} // Empty items should fail validation

	orderData, err := json.Marshal(order)
	require.NoError(t, err)

	// Process invalid order
	err = processOrder(ctx, orderData, validator, mockRepo)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "order validation failed")

	// Repository should not be called
	mockRepo.AssertNotCalled(t, "UpsertOrder")
	mockRepo.AssertNotCalled(t, "UpdateOrder")
}

func TestProcessOrder_RepositoryError(t *testing.T) {
	mockRepo := &MockIntegrationRepository{}
	validator := orders.NewValidator()
	ctx := context.Background()

	order := createValidTestOrder()
	orderData, err := json.Marshal(order)
	require.NoError(t, err)

	// Mock repository error
	mockRepo.On("OrderExists", ctx, "test123abc").Return(false, assert.AnError)

	// Process order
	err = processOrder(ctx, orderData, validator, mockRepo)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to check order existence")

	mockRepo.AssertExpectations(t)
}

func TestProcessOrder_UpsertError(t *testing.T) {
	mockRepo := &MockIntegrationRepository{}
	validator := orders.NewValidator()
	ctx := context.Background()

	order := createValidTestOrder()
	orderData, err := json.Marshal(order)
	require.NoError(t, err)

	// Mock repository calls with upsert error
	mockRepo.On("OrderExists", ctx, "test123abc").Return(false, nil)
	mockRepo.On("UpsertOrder", ctx, mock.Anything).Return(assert.AnError)

	// Process order
	err = processOrder(ctx, orderData, validator, mockRepo)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to save order to database")

	mockRepo.AssertExpectations(t)
}

func TestProcessOrder_ComplexOrder(t *testing.T) {
	mockRepo := &MockIntegrationRepository{}
	validator := orders.NewValidator()
	ctx := context.Background()

	// Create complex order with multiple items and sales
	order := &orders.Order{
		OrderUID:     "complex123",
		TrackNumber:  "COMPLEX456",
		Entry:        "WBIL",
		Locale:       "en",
		DateCreated:  time.Now(),
		CustomerID:   stringPtr("customer123"),
		ShardKey:     stringPtr("5"),
		SmID:         intPtr(42),
		Delivery: orders.Delivery{
			Name:    "Jane Doe",
			Phone:   "+1987654321",
			Zip:     stringPtr("12345"),
			City:    "Los Angeles",
			Address: "456 Oak Ave",
			Region:  "CA",
		},
		Payment: orders.Payment{
			Transaction:  "complex123",
			RequestID:    stringPtr("req789"),
			Currency:     "USD",
			Provider:     "paypal",
			Amount:       decimal.NewFromInt(250),
			PaymentDT:    time.Now().Unix(),
			Bank:         stringPtr("chase"),
			DeliveryCost: decimal.NewFromInt(15),
			GoodsTotal:   decimal.NewFromInt(235),
			CustomFee:    decimal.Zero,
		},
		Items: []orders.Item{
			{
				ChrtID:      11111,
				TrackNumber: "COMPLEX456",
				Price:       decimal.NewFromInt(100),
				Rid:         stringPtr("rid1"),
				Name:        stringPtr("Item 1"),
				Sale:        20, // 20% sale
				Size:        stringPtr("L"),
				TotalPrice:  decimal.NewFromInt(80), // Will be recalculated
				NmID:        22222,
				Brand:       stringPtr("Brand A"),
				Status:      200,
			},
			{
				ChrtID:      33333,
				TrackNumber: "COMPLEX456",
				Price:       decimal.NewFromInt(200),
				Rid:         stringPtr("rid2"),
				Name:        stringPtr("Item 2"),
				Sale:        25, // 25% sale
				Size:        stringPtr("M"),
				TotalPrice:  decimal.NewFromInt(150), // Will be recalculated
				NmID:        44444,
				Brand:       stringPtr("Brand B"),
				Status:      201,
			},
		},
	}

	orderData, err := json.Marshal(order)
	require.NoError(t, err)

	// Mock repository calls
	mockRepo.On("OrderExists", ctx, "complex123").Return(false, nil)
	mockRepo.On("UpsertOrder", ctx, mock.MatchedBy(func(o *orders.Order) bool {
		// Verify validation and auto-calculation worked
		if o.OrderUID != "complex123" {
			return false
		}
		
		// Check that total_price was recalculated for items with sales
		expectedItem1Total := decimal.NewFromInt(80) // 100 * (1 - 0.20)
		expectedItem2Total := decimal.NewFromInt(150) // 200 * (1 - 0.25)
		
		if !o.Items[0].TotalPrice.Equal(expectedItem1Total) {
			return false
		}
		if !o.Items[1].TotalPrice.Equal(expectedItem2Total) {
			return false
		}
		
		return true
	})).Return(nil)

	// Process complex order
	err = processOrder(ctx, orderData, validator, mockRepo)
	require.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func intPtr(i int) *int {
	return &i
}