package orders

import (
	"time"
	"github.com/shopspring/decimal"
)

// ===================
// Заказ (root entity) 
// ===================
type Order struct {
	OrderUID        string      `json:"order_uid" validate:"required,order_uid"`
	TrackNumber     string      `json:"track_number" validate:"required,track_number"`
	Entry           string      `json:"entry" validate:"required,entry"`
	Locale          string      `json:"locale" validate:"required,locale"`
	InternalSign    *string     `json:"internal_signature,omitempty"`
	CustomerID      *string     `json:"customer_id,omitempty"`
	DeliveryService *string     `json:"delivery_service,omitempty"`
	ShardKey        *string     `json:"shardkey,omitempty"`
	SmID            *int        `json:"sm_id,omitempty"`
	DateCreated     time.Time   `json:"date_created" validate:"required"`
	OofShard        *string     `json:"oof_shard,omitempty"`
	LastActivity    time.Time   `json:"-"` // не экспортируется в JSON

	Delivery Delivery `json:"delivery" validate:"required"`
	Payment  Payment  `json:"payment" validate:"required"`
	Items    []Item   `json:"items" validate:"required,min=1,dive"`
}

// ===================
// Доставка (1 к 1)
// ===================
type Delivery struct {
	OrderUID string  `json:"-"`                                  // FK → orders.order_uid
	Name     string  `json:"name" validate:"required,proper_name"` // обязательное: 2 слова, только буквы
	Phone    string  `json:"phone" validate:"required,phone"`      // обязательное: + и цифры
	Zip      *string `json:"zip,omitempty"`
	City     string  `json:"city" validate:"required,min=1"`    // обязательное
	Address  string  `json:"address" validate:"required,min=1"` // обязательное
	Region   string  `json:"region" validate:"required,min=1"`  // обязательное
	Email    *string `json:"email,omitempty" validate:"omitempty,email"`
}

// ===================
// Оплата (1 к 1)
// ===================
type Payment struct {
	Transaction  string          `json:"transaction" validate:"required,order_uid"` // PK = order_uid
	RequestID    *string         `json:"request_id,omitempty"`
	Currency     string          `json:"currency" validate:"required,currency"`   // ISO-4217 или crypto code
	Provider     string          `json:"provider" validate:"required,min=1"`      // строка
	Amount       decimal.Decimal `json:"amount" validate:"required"`              // общая сумма
	PaymentDT    int64           `json:"payment_dt" validate:"required,gt=0"`     // UNIX timestamp
	Bank         *string         `json:"bank,omitempty"`
	DeliveryCost decimal.Decimal `json:"delivery_cost" validate:"required"`
	GoodsTotal   decimal.Decimal `json:"goods_total" validate:"required"`
	CustomFee    decimal.Decimal `json:"custom_fee"`
}

// ===================
// Товар (1 ко многим)
// ===================
type Item struct {
	ID          int             `json:"-"`                                      // SERIAL в таблице
	OrderUID    string          `json:"-"`                                      // FK → orders.order_uid
	ChrtID      int64           `json:"chrt_id" validate:"required,gt=0"`       // обязательное
	TrackNumber string          `json:"track_number" validate:"required,track_number"` // должно совпадать с orders.track_number
	Price       decimal.Decimal `json:"price" validate:"required"`             // обязательное
	Rid         *string         `json:"rid,omitempty"`
	Name        *string         `json:"name,omitempty" validate:"omitempty,min=2"`
	Sale        int             `json:"sale" validate:"gte=0,lte=100"`          // скидка в процентах
	Size        *string         `json:"size,omitempty"`
	TotalPrice  decimal.Decimal `json:"total_price" validate:"required"`        // вычисляется автоматически
	NmID        int64           `json:"nm_id" validate:"required,gt=0"`         // обязательное
	Brand       *string         `json:"brand,omitempty"`
	Status      int             `json:"status" validate:"required"`             // статус товара
}