package orders

import (
	"regexp"
	"strings"
	"fmt"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// OrderValidator содержит валидатор с кастомными правилами
type OrderValidator struct {
	validator *validator.Validate
}

// NewValidator создает новый валидатор заказов
func NewValidator() *OrderValidator {
	v := validator.New()

	// Регистрируем кастомные валидаторы
	v.RegisterValidation("order_uid", validateOrderUID)
	v.RegisterValidation("track_number", validateTrackNumber)
	v.RegisterValidation("entry", validateEntry)
	v.RegisterValidation("phone", validatePhone)
	v.RegisterValidation("proper_name", validateProperName)
	v.RegisterValidation("currency", validateCurrency)
	v.RegisterValidation("locale", validateLocale)

	return &OrderValidator{validator: v}
}

// ValidateOrder проверяет весь заказ и исправляет вычисляемые поля
func (ov *OrderValidator) ValidateOrder(order *Order) error {
	// КРИТИЧНО: Проверяем наличие обязательных структур ДО исправления полей
	if err := ov.validateRequiredStructures(order); err != nil {
		return err
	}

	// Исправляем и пересчитываем поля
	ov.fixCalculatedFields(order)

	// Проверяем бизнес-правила
	if err := ov.validateBusinessRules(order); err != nil {
		return err
	}

	// Делаем базовую валидацию полей
	if err := ov.validator.Struct(order); err != nil {
		return err
	}

	return nil
}

// validateRequiredStructures проверяет наличие обязательных вложенных структур
func (ov *OrderValidator) validateRequiredStructures(order *Order) error {
	// Проверяем что Delivery не пустой
	if order.Delivery.Name == "" || order.Delivery.Phone == "" || 
	   order.Delivery.City == "" || order.Delivery.Address == "" || 
	   order.Delivery.Region == "" {
		return NewValidationError("delivery", "delivery information is required and cannot be empty")
	}

	// Проверяем что Payment не пустой
	if order.Payment.Transaction == "" || order.Payment.Currency == "" || 
	   order.Payment.Provider == "" {
		return NewValidationError("payment", "payment information is required and cannot be empty")
	}

	// Проверяем что есть хотя бы один товар
	if len(order.Items) == 0 {
		return NewValidationError("items", "at least one item is required")
	}

	// Проверяем что все товары имеют обязательные поля
	for i, item := range order.Items {
		if item.ChrtID == 0 || item.TrackNumber == "" || item.NmID == 0 {
			return NewValidationError(fmt.Sprintf("items[%d]", i), "item missing required fields (chrt_id, track_number, nm_id)")
		}
	}

	return nil
}

// fixCalculatedFields исправляет вычисляемые поля
func (ov *OrderValidator) fixCalculatedFields(order *Order) {
	// Устанавливаем OrderUID в связанных структурах
	order.Delivery.OrderUID = order.OrderUID
	for i := range order.Items {
		order.Items[i].OrderUID = order.OrderUID
	}

	// Форматируем имя
	if order.Delivery.Name != "" {
		order.Delivery.Name = formatProperName(order.Delivery.Name)
	}

	// Исправляем телефон
	if order.Delivery.Phone != "" {
		order.Delivery.Phone = formatPhone(order.Delivery.Phone)
	}

	// Пересчитываем goods_total если оно равно нулю
	if order.Payment.GoodsTotal.IsZero() && !order.Payment.Amount.IsZero() && !order.Payment.DeliveryCost.IsZero() {
		order.Payment.GoodsTotal = order.Payment.Amount.Sub(order.Payment.DeliveryCost).Sub(order.Payment.CustomFee)
	}

	// Пересчитываем total_price для каждого товара
	for i := range order.Items {
		item := &order.Items[i]
		if !item.Price.IsZero() && item.Sale >= 0 {
			saleDecimal := decimal.NewFromInt(int64(item.Sale)).Div(decimal.NewFromInt(100))
			item.TotalPrice = item.Price.Mul(decimal.NewFromInt(1).Sub(saleDecimal))
		}
		// Устанавливаем track_number как в заказе
		item.TrackNumber = order.TrackNumber
	}

	// Пересчитываем общую сумму если нужно
	if order.Payment.Amount.IsZero() {
		order.Payment.Amount = order.Payment.DeliveryCost.Add(order.Payment.GoodsTotal).Add(order.Payment.CustomFee)
	}
}

// validateBusinessRules проверяет бизнес-логику
func (ov *OrderValidator) validateBusinessRules(order *Order) error {
	// Проверяем что transaction = order_uid
	if order.Payment.Transaction != order.OrderUID {
		return NewValidationError("payment.transaction", "must equal order_uid")
	}

	// Проверяем что у всех товаров одинаковый track_number
	for i, item := range order.Items {
		if item.TrackNumber != order.TrackNumber {
			return NewValidationError("items["+strconv.Itoa(i)+"].track_number", "must match order track_number")
		}
	}

	// Проверяем суммы (с допуском на погрешность decimal)
	if !order.Payment.Amount.IsZero() {
		expected := order.Payment.DeliveryCost.Add(order.Payment.GoodsTotal).Add(order.Payment.CustomFee)
		// Используем малую погрешность для сравнения decimal
		diff := order.Payment.Amount.Sub(expected).Abs()
		tolerance := decimal.NewFromFloat(0.01) // 1 копейка допуск
		if diff.GreaterThan(tolerance) {
			return NewValidationError("payment.amount",
				fmt.Sprintf("must equal delivery_cost + goods_total + custom_fee (expected %s, got %s)",
					expected.String(), order.Payment.Amount.String()))
		}
	}

	return nil
}

// Кастомные валидаторы

func validateOrderUID(fl validator.FieldLevel) bool {
	orderUID := fl.Field().String()
	if len(orderUID) == 0 || len(orderUID) > 32 {
		return false
	}
	matched, _ := regexp.MatchString(`^[a-z0-9]+$`, orderUID)
	return matched
}

func validateTrackNumber(fl validator.FieldLevel) bool {
	trackNumber := fl.Field().String()
	if len(trackNumber) == 0 || len(trackNumber) > 32 {
		return false
	}
	matched, _ := regexp.MatchString(`^[A-Z0-9]+$`, trackNumber)
	return matched
}

func validateEntry(fl validator.FieldLevel) bool {
	entry := fl.Field().String()
	if len(entry) == 0 || len(entry) > 16 {
		return false
	}
	matched, _ := regexp.MatchString(`^[A-Z]+$`, entry)
	return matched
}

func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	if len(phone) == 0 {
		return false
	}
	// Должен начинаться с + и содержать только цифры
	matched, _ := regexp.MatchString(`^\+[1-9][0-9]{6,14}$`, phone)
	return matched
}

func validateProperName(fl validator.FieldLevel) bool {
	name := fl.Field().String()
	if len(name) == 0 {
		return false
	}
	// Минимум 2 слова, только буквы и пробелы
	words := strings.Fields(name)
	if len(words) < 2 {
		return false
	}
	for _, word := range words {
		matched, _ := regexp.MatchString(`^[a-zA-Zа-яА-Я]+$`, word)
		if !matched {
			return false
		}
	}
	return true
}

func validateCurrency(fl validator.FieldLevel) bool {
	currency := fl.Field().String()
	if len(currency) != 3 {
		return false
	}
	// Популярные валюты
	currencies := map[string]bool{
		"USD": true, "EUR": true, "RUB": true, "GBP": true,
		"JPY": true, "CHF": true, "CAD": true, "AUD": true,
		"CNY": true, "KRW": true, "INR": true, "BRL": true,
	}
	return currencies[strings.ToUpper(currency)]
}

func validateLocale(fl validator.FieldLevel) bool {
	locale := fl.Field().String()
	if len(locale) < 2 || len(locale) > 5 {
		return false
	}
	matched, _ := regexp.MatchString(`^[a-z]{2}(_[A-Z]{2})?$`, locale)
	return matched
}

// Вспомогательные функции для форматирования

func formatProperName(name string) string {
	words := strings.Fields(name)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
		}
	}
	return strings.Join(words, " ")
}

func formatPhone(phone string) string {
	// Убираем все кроме цифр и +
	cleaned := regexp.MustCompile(`[^\d+]`).ReplaceAllString(phone, "")

	// Если нет +, добавляем его
	if !strings.HasPrefix(cleaned, "+") {
		cleaned = "+" + cleaned
	}

	return cleaned
}

// ValidationError представляет ошибку валидации
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func NewValidationError(field, message string) ValidationError {
	return ValidationError{Field: field, Message: message}
}