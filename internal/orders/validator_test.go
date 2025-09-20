package orders

import (
	// "context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderValidator_ValidateOrder_ValidOrder(t *testing.T) {
	validator := NewValidator()

	order := &Order{
		OrderUID:    "test123abc",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: Delivery{
			Name:    "John Smith",
			Phone:   "+1234567890",
			City:    "New York",
			Address: "123 Main St",
			Region:  "NY",
		},
		Payment: Payment{
			Transaction:  "test123abc",
			Currency:     "USD",
			Provider:     "stripe",
			Amount:       decimal.NewFromInt(100),
			PaymentDT:    time.Now().Unix(),
			DeliveryCost: decimal.NewFromInt(50),
			GoodsTotal:   decimal.NewFromInt(50),
			CustomFee:    decimal.Zero,
		},
		Items: []Item{
			{
				ChrtID:      12345,
				TrackNumber: "TRACK123",
				Price:       decimal.NewFromInt(50),
				Sale:        0,
				TotalPrice:  decimal.NewFromInt(50),
				NmID:        67890,
				Status:      200,
			},
		},
	}

	err := validator.ValidateOrder(order)
	assert.NoError(t, err)

	// Проверяем что OrderUID установлен в связанных структурах
	assert.Equal(t, "test123abc", order.Delivery.OrderUID)
	assert.Equal(t, "test123abc", order.Items[0].OrderUID)
}

func TestOrderValidator_ValidateOrder_MissingDelivery(t *testing.T) {
	validator := NewValidator()

	order := &Order{
		OrderUID:    "test123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		// КРИТИЧНО: Отсутствуют обязательные поля доставки
		Delivery: Delivery{
			// Name отсутствует
			Phone:   "+1234567890",
			City:    "New York",
			Address: "123 Main St",
			// Region отсутствует
		},
		Payment: Payment{
			Transaction: "test123",
			Currency:    "USD",
			Provider:    "stripe",
			Amount:      decimal.NewFromInt(100),
			PaymentDT:   time.Now().Unix(),
		},
		Items: []Item{
			{
				ChrtID:      12345,
				TrackNumber: "TRACK123",
				Price:       decimal.NewFromInt(50),
				NmID:        67890,
				Status:      200,
			},
		},
	}

	err := validator.ValidateOrder(order)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "delivery")
	assert.Contains(t, err.Error(), "required")
}

func TestOrderValidator_ValidateOrder_MissingPayment(t *testing.T) {
	validator := NewValidator()

	order := &Order{
		OrderUID:    "test123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: Delivery{
			Name:    "John Smith",
			Phone:   "+1234567890",
			City:    "New York",
			Address: "123 Main St",
			Region:  "NY",
		},
		// КРИТИЧНО: Отсутствуют обязательные поля платежа
		Payment: Payment{
			// Transaction отсутствует
			// Currency отсутствует
			Provider: "stripe",
		},
		Items: []Item{
			{
				ChrtID:      12345,
				TrackNumber: "TRACK123",
				Price:       decimal.NewFromInt(50),
				NmID:        67890,
				Status:      200,
			},
		},
	}

	err := validator.ValidateOrder(order)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "payment")
	assert.Contains(t, err.Error(), "required")
}

func TestOrderValidator_ValidateOrder_EmptyItems(t *testing.T) {
	validator := NewValidator()

	order := &Order{
		OrderUID:    "test123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: Delivery{
			Name:    "John Smith",
			Phone:   "+1234567890",
			City:    "New York",
			Address: "123 Main St",
			Region:  "NY",
		},
		Payment: Payment{
			Transaction: "test123",
			Currency:    "USD",
			Provider:    "stripe",
		},
		Items: []Item{}, // КРИТИЧНО: Пустой массив товаров
	}

	err := validator.ValidateOrder(order)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "items")
	assert.Contains(t, err.Error(), "required")
}

func TestOrderValidator_ValidateOrder_IncompleteItems(t *testing.T) {
	validator := NewValidator()

	order := &Order{
		OrderUID:    "test123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: Delivery{
			Name:    "John Smith",
			Phone:   "+1234567890",
			City:    "New York",
			Address: "123 Main St",
			Region:  "NY",
		},
		Payment: Payment{
			Transaction: "test123",
			Currency:    "USD",
			Provider:    "stripe",
		},
		Items: []Item{
			{
				// КРИТИЧНО: ChrtID отсутствует (0)
				TrackNumber: "TRACK123",
				Price:       decimal.NewFromInt(50),
				// КРИТИЧНО: NmID отсутствует (0)
				Status: 200,
			},
		},
	}

	err := validator.ValidateOrder(order)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "items[0]")
	assert.Contains(t, err.Error(), "required fields")
}

func TestOrderValidator_ValidateOrder_InvalidOrderUID(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name     string
		orderUID string
	}{
		{"uppercase", "TEST123"},
		{"special_chars", "test@123"},
		{"too_long", "this_is_a_very_long_order_uid_that_exceeds_32_characters"},
		{"empty", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := &Order{
				OrderUID:    tt.orderUID,
				TrackNumber: "TRACK123",
				Entry:       "WBIL",
				Locale:      "en",
				DateCreated: time.Now(),
				Delivery: Delivery{
					Name:    "John Smith",
					Phone:   "+1234567890",
					City:    "New York",
					Address: "123 Main St",
					Region:  "NY",
				},
				Payment: Payment{
					Transaction: tt.orderUID,
					Currency:    "USD",
					Provider:    "stripe",
				},
				Items: []Item{
					{
						ChrtID:      12345,
						TrackNumber: "TRACK123",
						Price:       decimal.NewFromInt(50),
						NmID:        67890,
						Status:      200,
					},
				},
			}

			err := validator.ValidateOrder(order)
			assert.Error(t, err)
		})
	}
}

func TestOrderValidator_ValidateOrder_InvalidTrackNumber(t *testing.T) {
	validator := NewValidator()

	order := &Order{
		OrderUID:    "test123",
		TrackNumber: "track123", // lowercase not allowed
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: Delivery{
			Name:    "John Smith",
			Phone:   "+1234567890",
			City:    "New York",
			Address: "123 Main St",
			Region:  "NY",
		},
		Payment: Payment{
			Transaction: "test123",
			Currency:    "USD",
			Provider:    "stripe",
		},
		Items: []Item{
			{
				ChrtID:      12345,
				TrackNumber: "track123", // будет исправлено автоматически на основе order.TrackNumber
				Price:       decimal.NewFromInt(50),
				NmID:        67890,
				Status:      200,
			},
		},
	}

	err := validator.ValidateOrder(order)
	assert.Error(t, err)
}

func TestOrderValidator_ValidateOrder_AutoCalculation(t *testing.T) {
	validator := NewValidator()

	order := &Order{
		OrderUID:    "test123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: Delivery{
			Name:    "john smith", // должно форматироваться в "John Smith"
			Phone:   "1234567890", // должно добавиться "+"
			City:    "New York",
			Address: "123 Main St",
			Region:  "NY",
		},
		Payment: Payment{
			Transaction:  "test123",
			Currency:     "USD",
			Provider:     "stripe",
			Amount:       decimal.NewFromInt(100),
			PaymentDT:    time.Now().Unix(),
			DeliveryCost: decimal.NewFromInt(25),
			GoodsTotal:   decimal.Zero, // должно вычислиться
			CustomFee:    decimal.Zero,
		},
		Items: []Item{
			{
				ChrtID:      12345,
				TrackNumber: "TRACK123",
				Price:       decimal.NewFromInt(100),
				Sale:        25,           // 25% скидка
				TotalPrice:  decimal.Zero, // должно вычислиться
				NmID:        67890,
				Status:      200,
			},
		},
	}

	err := validator.ValidateOrder(order)
	require.NoError(t, err)

	// Проверяем автоматические исправления
	assert.Equal(t, "John Smith", order.Delivery.Name)
	assert.Equal(t, "+1234567890", order.Delivery.Phone)

	// Проверяем автовычисления
	expectedItemTotal := decimal.NewFromInt(75) // 100 * (1 - 0.25)
	assert.True(t, order.Items[0].TotalPrice.Equal(expectedItemTotal))

	expectedGoodsTotal := decimal.NewFromInt(75) // 100 - 25 - 0
	assert.True(t, order.Payment.GoodsTotal.Equal(expectedGoodsTotal))
}

func TestOrderValidator_ValidateOrder_TransactionMismatch(t *testing.T) {
	validator := NewValidator()

	order := &Order{
		OrderUID:    "test123",
		TrackNumber: "TRACK123",
		Entry:       "WBIL",
		Locale:      "en",
		DateCreated: time.Now(),
		Delivery: Delivery{
			Name:    "John Smith",
			Phone:   "+1234567890",
			City:    "New York",
			Address: "123 Main St",
			Region:  "NY",
		},
		Payment: Payment{
			Transaction: "different123", // КРИТИЧНО: не совпадает с order_uid
			Currency:    "USD",
			Provider:    "stripe",
			Amount:      decimal.NewFromInt(100),
			PaymentDT:   time.Now().Unix(),
		},
		Items: []Item{
			{
				ChrtID:      12345,
				TrackNumber: "TRACK123",
				Price:       decimal.NewFromInt(50),
				NmID:        67890,
				Status:      200,
			},
		},
	}

	err := validator.ValidateOrder(order)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "payment.transaction")
	assert.Contains(t, err.Error(), "must equal order_uid")
}

func TestFormatProperName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"john smith", "John Smith"},
		{"MARY JOHNSON", "Mary Johnson"},
		{"alice BOB charlie", "Alice Bob Charlie"},
		{"", ""},
		{"single", "Single"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := formatProperName(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatPhone(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"1234567890", "+1234567890"},
		{"+1234567890", "+1234567890"},
		{"(123) 456-7890", "+1234567890"},
		{"+1 (234) 567-8900", "+12345678900"},
		{" +7 (123) 456-78-90 ", "+71234567890"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := formatPhone(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
