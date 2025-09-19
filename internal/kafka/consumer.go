package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

// Consumer представляет Kafka consumer
type Consumer struct {
	reader      *kafka.Reader
	orderChan   chan []byte
	errorChan   chan error
	stopChan    chan struct{}
	stopped     bool
}

// ConsumerConfig конфигурация consumer'а
type ConsumerConfig struct {
	Brokers  []string
	Topic    string
	GroupID  string
	MinBytes int
	MaxBytes int
}

// NewConsumer создает новый Kafka consumer
func NewConsumer(config ConsumerConfig) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  config.Brokers,
		Topic:    config.Topic,
		GroupID:  config.GroupID,
		MinBytes: config.MinBytes,
		MaxBytes: config.MaxBytes,
		// Настройки для надежности
		CommitInterval: time.Second,     // Коммитим оффсеты каждую секунду
		StartOffset:    kafka.LastOffset, // Начинаем с последнего сообщения
		// Автокоммит отключен - будем коммитить вручную
		ReadBackoffMin: 100 * time.Millisecond,
		ReadBackoffMax: time.Second,
	})

	return &Consumer{
		reader:    reader,
		orderChan: make(chan []byte, 100), // Буферизованный канал
		errorChan: make(chan error, 10),
		stopChan:  make(chan struct{}),
		stopped:   false,
	}
}

// Start запускает consumer в отдельной горутине
func (c *Consumer) Start(ctx context.Context) {
	go c.consume(ctx)
}

// Stop останавливает consumer
func (c *Consumer) Stop() error {
	if c.stopped {
		return nil
	}

	c.stopped = true
	close(c.stopChan)
	
	return c.reader.Close()
}

// Orders возвращает канал с заказами
func (c *Consumer) Orders() <-chan []byte {
	return c.orderChan
}

// Errors возвращает канал с ошибками
func (c *Consumer) Errors() <-chan error {
	return c.errorChan
}

// consume читает сообщения из Kafka
func (c *Consumer) consume(ctx context.Context) {
	defer close(c.orderChan)
	defer close(c.errorChan)

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stopChan:
			return
		default:
			// Читаем сообщение с таймаутом
			message, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if err == context.Canceled {
					return
				}
				c.errorChan <- fmt.Errorf("failed to fetch message: %w", err)
				continue
			}

			// Отправляем сообщение в канал
			select {
			case c.orderChan <- message.Value:
				// Коммитим сообщение только после успешной отправки
				if err := c.reader.CommitMessages(ctx, message); err != nil {
					c.errorChan <- fmt.Errorf("failed to commit message: %w", err)
				}
			case <-ctx.Done():
				return
			case <-c.stopChan:
				return
			}
		}
	}
}

// Producer представляет Kafka producer для тестирования
type Producer struct {
	writer *kafka.Writer
}

// ProducerConfig конфигурация producer'а
type ProducerConfig struct {
	Brokers []string
	Topic   string
}

// NewProducer создает новый Kafka producer
func NewProducer(config ProducerConfig) *Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(config.Brokers...),
		Topic:        config.Topic,
		Balancer:     &kafka.LeastBytes{}, // Балансировщик
		RequiredAcks: kafka.RequireAll,     // Ждем подтверждения от всех реплик
		Async:        false,                // Синхронная отправка
		Completion: func(messages []kafka.Message, err error) {
			// Callback для обработки результата отправки
			if err != nil {
				fmt.Printf("Failed to send messages: %v\n", err)
			}
		},
	}

	return &Producer{writer: writer}
}

// SendOrder отправляет заказ в Kafka
func (p *Producer) SendOrder(ctx context.Context, order interface{}) error {
	data, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("failed to marshal order: %w", err)
	}

	message := kafka.Message{
		Value: data,
		Time:  time.Now(),
	}

	return p.writer.WriteMessages(ctx, message)
}

// Close закрывает producer
func (p *Producer) Close() error {
	return p.writer.Close()
}

// HealthCheck проверяет соединение с Kafka
func HealthCheck(ctx context.Context, brokers []string) error {
	// Создаем временное соединение для проверки
	conn, err := kafka.DialContext(ctx, "tcp", brokers[0])
	if err != nil {
		return fmt.Errorf("failed to dial kafka broker: %w", err)
	}
	defer conn.Close()

	// Получаем метаданные
	_, err = conn.ReadPartitions()
	if err != nil {
		return fmt.Errorf("failed to read partitions: %w", err)
	}

	return nil
}