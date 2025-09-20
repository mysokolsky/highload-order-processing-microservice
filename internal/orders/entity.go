package orders

import (
	"github.com/shopspring/decimal"
	"time"
)

// ===================
// Заказ (root entity)
// ===================
type Order struct {
	OrderUID        string    `json:"order_uid" validate:"required,order_uid"`       // "order_uid": "b563feb7b2b84b6test", Обязательное поле. только малые английские буквы и цифры (Это PRIMARY KEY)
	TrackNumber     string    `json:"track_number" validate:"required,track_number"` // "track_number": "WBILMTESTTRACK", // Обязательное поле. только большие английские буквы
	Entry           string    `json:"entry" validate:"required,entry"`               // "entry": "WBIL", // Обязательное. только большие буквы
	Locale          string    `json:"locale" validate:"required,locale"`             // "locale": "en", // Обязательное поле. Только англ буквы
	InternalSign    *string   `json:"internal_signature,omitempty"`                  // "internal_signature": "", // Не обязательное поле
	CustomerID      *string   `json:"customer_id,omitempty"`                         // "customer_id": "test", // НЕ обязательное поле
	DeliveryService *string   `json:"delivery_service,omitempty"`                    // "delivery_service": "meest", // Не обязательное поле.
	ShardKey        *string   `json:"shardkey,omitempty"`                            // "shardkey": "9", // Не обязательное поле.
	SmID            *int      `json:"sm_id,omitempty"`                               // "sm_id": 99, // Не обязательное поле.
	DateCreated     time.Time `json:"date_created" validate:"required"`              // "date_created": "2021-11-26T06:22:19Z", // Обязательное поле. Обязательно строка в формате таймстампа
	OofShard        *string   `json:"oof_shard,omitempty"`                           // "oof_shard": "1" // Не обязательное поле.
	LastActivity    time.Time `json:"-"`                                             // !!! Специальный столбец. Последний таймстамп доступа к заказу. Не экспортируется в JSON

	Delivery Delivery `json:"delivery" validate:"required"`         // "delivery": { // Обязательная таблица.
	Payment  Payment  `json:"payment" validate:"required"`          // "payment": { // Обязательная таблица
	Items    []Item   `json:"items" validate:"required,min=1,dive"` // "items": [ // Обязательно хотя бы 1 item в слайсе
}

// ===================
// Доставка (1 к 1)
// ===================
type Delivery struct {
	OrderUID string  `json:"-"`                                          // FK → orders.order_uid. Не записывается в json
	Name     string  `json:"name" validate:"required,proper_name"`       // обязательное. минимум 2 слова, только буквы, первые заглавные
	Phone    string  `json:"phone" validate:"required,phone"`            // обязательное.  + и цифры
	Zip      *string `json:"zip,omitempty"`                              // Не обязаьельное. Только цифры
	City     string  `json:"city" validate:"required,min=1"`             // обязательное, минимум 1 слово
	Address  string  `json:"address" validate:"required,min=1"`          // обязательное, минимум 1 слово
	Region   string  `json:"region" validate:"required,min=1"`           // обязательное, минимум 1 слово
	Email    *string `json:"email,omitempty" validate:"omitempty,email"` // Не обязательное. Сделать через фильтрацию регуляркой для стандартной электронной почты
}

// ===================
// Оплата (1 к 1)
// ===================
type Payment struct {
	Transaction  string          `json:"transaction" validate:"required,order_uid"` // PK = order_uid
	RequestID    *string         `json:"request_id,omitempty"`                      // Не обязательное поле. Может быть пустым
	Currency     string          `json:"currency" validate:"required,currency"`     // Обязательное. Только большие буквы. Коды валют: ISO-4217 или крипта
	Provider     string          `json:"provider" validate:"required,min=1"`        // Обязательное. Cтрока
	Amount       decimal.Decimal `json:"amount" validate:"required"`                // общая стоимость = DeliveryCost + GoodsTotal. Только цифры
	PaymentDT    int64           `json:"payment_dt" validate:"required,gt=0"`       // UNIX timestamp ?
	Bank         *string         `json:"bank,omitempty"`                            // Не обязательное поле. Только строка
	DeliveryCost decimal.Decimal `json:"delivery_cost" validate:"required"`         // Цена доставки. Только цифры
	GoodsTotal   decimal.Decimal `json:"goods_total" validate:"required"`           // Цена товаров без доставки.
	CustomFee    decimal.Decimal `json:"custom_fee"`                                // Обязательное поле. только цифры. Таможенный сбор
}

// ===================
// Товар (1 ко многим)
// ===================
type Item struct {
	ID          int             `json:"-"`                                             // SERIAL в таблице
	OrderUID    string          `json:"-"`                                             // FK → orders.order_uid
	ChrtID      int64           `json:"chrt_id" validate:"required,gt=0"`              // обязательное
	TrackNumber string          `json:"track_number" validate:"required,track_number"` // должно совпадать с orders.track_number
	Price       decimal.Decimal `json:"price" validate:"required"`                     // обязательное. Цена товара без скидки
	Rid         *string         `json:"rid,omitempty"`                                 // Не обязательное. Только буквы и цифры.
	Name        *string         `json:"name,omitempty" validate:"omitempty,min=2"`     // Не обязательное. Название товара. Минимум 1 слово
	Sale        int             `json:"sale" validate:"gte=0,lte=100"`                 // Обязательное. скидка в процентах
	Size        *string         `json:"size,omitempty"`                                // Не обязательное поле. Строка
	TotalPrice  decimal.Decimal `json:"total_price" validate:"required"`               // Цена товара со скидкой = Price * (1 - Sale/100)
	NmID        int64           `json:"nm_id" validate:"required,gt=0"`                // обязательное
	Brand       *string         `json:"brand,omitempty"`                               // Не обязательное. Имя бренда.
	Status      int             `json:"status" validate:"required"`                    // Обязательное. статус товара
}
