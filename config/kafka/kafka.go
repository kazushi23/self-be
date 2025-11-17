package kafkaUtil

import (
	"context"
	"fmt"
	"govtech/boilerplate/config/toml"
	"time"

	"github.com/segmentio/kafka-go"
)

// Global Kafka client
var Kafka *KafkaClient

// KafkaClient wraps kafka.Writer and kafka.Reader
type KafkaClient struct {
	Writer *kafka.Writer
	Reader *kafka.Reader
}

// Initialize Kafka client (producer + optional consumer)
func NewKafkaClient() error {
	if Kafka != nil {
		return nil
	}

	conf := toml.GetConfig().Kafka // assume you have toml config like Redis

	if len(conf.Brokers) == 0 {
		return fmt.Errorf("no Kafka brokers provided in config")
	}

	writer := &kafka.Writer{
		Addr:         kafka.TCP(conf.Brokers...),
		Topic:        conf.Topic, // default topic, can be overridden
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
	}

	// Optional Reader
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   conf.Brokers,
		Topic:     conf.Topic,
		Partition: 0,
		MinBytes:  1,    // 1B
		MaxBytes:  10e6, // 10MB
		MaxWait:   2 * time.Second,
	})

	Kafka = &KafkaClient{Writer: writer, Reader: reader}
	fmt.Println("Kafka client initialized successfully")
	return nil
}

// Auto-init when package is imported
func init() {
	fmt.Println("kafka init")
	err := NewKafkaClient()
	if err != nil {
		fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!! failed to connect Kafka client:", err)
	}
}

// Produce a message to a given topic
func (k *KafkaClient) Produce(ctx context.Context, topic string, key, value []byte) error {
	if Kafka == nil || Kafka.Writer == nil {
		if err := NewKafkaClient(); err != nil {
			return err
		}
	}

	msg := kafka.Message{
		Key:   key,
		Value: value,
		Time:  time.Now(),
	}
	if topic != "" {
		Kafka.Writer.Topic = topic
	}
	err := Kafka.Writer.WriteMessages(ctx, msg)
	if err != nil {
		fmt.Println("Kafka produce error:", err)
	}
	return err
}

// Consume a message (blocking read example)
func (k *KafkaClient) Consume(ctx context.Context) (string, string, error) {
	if Kafka == nil || Kafka.Reader == nil {
		if err := NewKafkaClient(); err != nil {
			return "", "", err
		}
	}
	m, err := Kafka.Reader.ReadMessage(ctx)
	if err != nil {
		return "", "", err
	}
	return string(m.Key), string(m.Value), nil
}

// Close Kafka writer and reader
func (k *KafkaClient) Close() {
	if k.Writer != nil {
		k.Writer.Close()
	}
	if k.Reader != nil {
		k.Reader.Close()
	}
}

func GetKafkaClient() (*KafkaClient, error) {
	if Kafka == nil {
		err := NewKafkaClient()
		if err != nil {
			return nil, err
		}
		return Kafka, nil
	}
	return Kafka, nil
}
