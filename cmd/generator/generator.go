package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	// "os"
	"time"

	"github.com/joho/godotenv"
	"github.com/shopspring/decimal"

	// "demo-service/internal/config"
	"demo-service/internal/config"
	"demo-service/internal/kafka"
	"demo-service/internal/orders"
)

// Генератор тестовых данных для заказов
func main() {

	err := godotenv.Load()

	// Загружаем конфиг
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Используем cfg.KafkaBrokers
	producerConfig := kafka.ProducerConfig{
		Brokers: cfg.KafkaBrokers,
		Topic:   cfg.KafkaTopic,
	}

	log.Printf("Конфигурация генератора заказов: %+v\n", producerConfig)

	producer := kafka.NewProducer(producerConfig)
	defer producer.Close()

	fmt.Println("🎲 Запускаем генератор заказов...")
	fmt.Println("Нажмите Ctrl+C для остановки...")

	ctx := context.Background()

	// Создаем локальный генератор случайных чисел
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Генерируем заказы каждые 5 секунд
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			order := generateTestOrder(rng)

			if err := producer.SendOrder(ctx, order); err != nil {
				log.Printf("❌ Генератор не может отправить заказ: %v", err)
			} else {
				fmt.Printf("✅ Генератор успешно отправил заказ: %s\n", order.OrderUID)
			}
		}
	}
}

// generateTestOrder создает тестовый заказ
func generateTestOrder(rng *rand.Rand) *orders.Order {
	orderUID := generateOrderUID(rng)
	trackNumber := generateTrackNumber(rng)

	deliveryCost := decimal.NewFromInt(int64(rng.Intn(1000) + 200)) // 200-1200
	customFee := decimal.NewFromInt(int64(rng.Intn(100)))           // 0-100

	// Генерируем товары
	items := generateItems(rng, trackNumber, 1+rng.Intn(3)) // 1-3 товара

	// Вычисляем общую стоимость товаров
	var goodsTotal decimal.Decimal
	for _, item := range items {
		goodsTotal = goodsTotal.Add(item.TotalPrice)
	}

	amount := goodsTotal.Add(deliveryCost).Add(customFee)

	return &orders.Order{
		OrderUID:        orderUID,
		TrackNumber:     trackNumber,
		Entry:           "WBIL",
		Locale:          "en",
		InternalSign:    stringPtr(""),
		CustomerID:      stringPtr("test_customer_" + fmt.Sprintf("%d", rng.Intn(1000))),
		DeliveryService: stringPtr("meest"),
		ShardKey:        stringPtr(fmt.Sprintf("%d", rng.Intn(10))),
		SmID:            intPtr(rng.Intn(100)),
		DateCreated:     time.Now(),
		OofShard:        stringPtr("1"),

		Delivery: orders.Delivery{
			Name:    generateName(rng),
			Phone:   generatePhone(rng),
			Zip:     stringPtr(fmt.Sprintf("%d", 100000+rng.Intn(900000))),
			City:    randomChoice(rng, []string{"Moscow", "Saint Petersburg", "Novosibirsk", "Yekaterinburg", "Kazan"}),
			Address: fmt.Sprintf("Street %d, House %d", rng.Intn(100)+1, rng.Intn(200)+1),
			Region:  randomChoice(rng, []string{"Moscow Region", "Leningrad Region", "Novosibirsk Region", "Sverdlovsk Region"}),
			Email:   stringPtr(generateEmail(rng)),
		},

		Payment: orders.Payment{
			Transaction:  orderUID,
			RequestID:    stringPtr(""),
			Currency:     randomChoice(rng, []string{"USD", "EUR", "RUB"}),
			Provider:     randomChoice(rng, []string{"wbpay", "sberbank", "tinkoff", "yandex"}),
			Amount:       amount,
			PaymentDT:    time.Now().Unix(),
			Bank:         stringPtr(randomChoice(rng, []string{"sberbank", "vtb", "alpha", "tinkoff"})),
			DeliveryCost: deliveryCost,
			GoodsTotal:   goodsTotal,
			CustomFee:    customFee,
		},

		Items: items,
	}
}

// generateItems создает список товаров
func generateItems(rng *rand.Rand, trackNumber string, count int) []orders.Item {
	items := make([]orders.Item, count)

	itemNames := []string{"Smartphone", "Laptop", "Headphones", "Watch", "Tablet", "Camera", "Speaker", "Monitor"}
	brands := []string{"Apple", "Samsung", "Sony", "LG", "Xiaomi", "Huawei", "Dell", "HP"}

	for i := 0; i < count; i++ {
		price := decimal.NewFromInt(int64(rng.Intn(2000) + 100)) // 100-2100
		sale := rng.Intn(51)                                     // 0-50%

		// Вычисляем totalPrice: price * (1 - sale/100)
		saleDecimal := decimal.NewFromInt(int64(sale)).Div(decimal.NewFromInt(100))
		totalPrice := price.Mul(decimal.NewFromInt(1).Sub(saleDecimal))

		items[i] = orders.Item{
			ChrtID:      int64(rng.Intn(99999999) + 1000000), // 7-8 digit number
			TrackNumber: trackNumber,
			Price:       price,
			Rid:         stringPtr(generateOrderUID(rng)),
			Name:        stringPtr(randomChoice(rng, itemNames)),
			Sale:        sale,
			Size:        stringPtr(randomChoice(rng, []string{"S", "M", "L", "XL", "0", "1", "2"})),
			TotalPrice:  totalPrice,
			NmID:        int64(rng.Intn(9999999) + 1000000), // 7 digit number
			Brand:       stringPtr(randomChoice(rng, brands)),
			Status:      randomChoice(rng, []int{200, 201, 202, 300, 400}),
		}
	}

	return items
}

// Вспомогательные функции для генерации данных

func generateOrderUID(rng *rand.Rand) string {
	chars := "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, rng.Intn(15)+10) // 10-24 символа
	for i := range result {
		result[i] = chars[rng.Intn(len(chars))]
	}
	return string(result)
}

func generateTrackNumber(rng *rand.Rand) string {
	chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, rng.Intn(10)+10) // 10-19 символов
	for i := range result {
		result[i] = chars[rng.Intn(len(chars))]
	}
	return string(result)
}

func generateName(rng *rand.Rand) string {
	firstNames := []string{"John", "Jane", "Michael", "Sarah", "David", "Emily", "Robert", "Lisa", "William", "Jennifer"}
	lastNames := []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez", "Martinez"}

	return randomChoice(rng, firstNames) + " " + randomChoice(rng, lastNames)
}

func generatePhone(rng *rand.Rand) string {
	// Генерируем номер в формате +7XXXXXXXXXX
	number := fmt.Sprintf("+7%d", 9000000000+rng.Int63n(1000000000))
	return number
}

func generateEmail(rng *rand.Rand) string {
	domains := []string{"gmail.com", "yahoo.com", "hotmail.com", "outlook.com", "mail.ru"}
	username := fmt.Sprintf("user%d", rng.Intn(10000))
	return username + "@" + randomChoice(rng, domains)
}

func randomChoice[T any](rng *rand.Rand, slice []T) T {
	return slice[rng.Intn(len(slice))]
}

func intPtr(i int) *int {
	return &i
}

func stringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
