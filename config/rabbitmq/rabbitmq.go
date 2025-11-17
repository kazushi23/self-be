package rabbitUtil

import (
	"fmt"
	"govtech/boilerplate/config/toml"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

var RabbitMQ *RabbitMQClient

type RabbitMQClient struct {
	Connection *amqp.Connection
	Channel    *amqp.Channel
}

// Initialize the RabbitMQ client
func NewRabbitMQClient() error {
	if RabbitMQ != nil {
		return nil
	}

	conf := toml.GetConfig().RabbitMq // assume config section [RabbitMQ]

	url := fmt.Sprintf("amqp://%s:%s@%s/",
		conf.Username,
		conf.Password,
		conf.Host,
	)

	conn, err := amqp.DialConfig(url, amqp.Config{
		Properties: amqp.Table{
			"connection_name": "govtech-service",
		},
		Heartbeat: 10 * time.Second,
		Locale:    "en_US",
	})
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to open RabbitMQ channel: %v", err)
	}

	RabbitMQ = &RabbitMQClient{Connection: conn, Channel: ch}
	fmt.Println("✅ RabbitMQ client initialized successfully")
	return nil
}

// Auto-init on import
func init() {
	fmt.Println("rabbitmq init")
	err := NewRabbitMQClient()
	if err != nil {
		fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!! failed to connect RabbitMQ client:", err)
	}
}

// DeclareQueue ensures a queue exists before publishing/consuming
func (r *RabbitMQClient) DeclareQueue(queueName string) (amqp.Queue, error) {
	return r.Channel.QueueDeclare(
		queueName,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,   // args
	)
}

// Publish a message
func (r *RabbitMQClient) Publish(queueName string, body string) error {
	if RabbitMQ == nil || RabbitMQ.Channel == nil {
		if err := NewRabbitMQClient(); err != nil {
			return err
		}
	}

	_, err := r.DeclareQueue(queueName)
	if err != nil {
		return err
	}

	return r.Channel.Publish(
		"",        // exchange
		queueName, // routing key (queue name)
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(body),
		},
	)
}

// Consume messages
func (r *RabbitMQClient) Consume(queueName string, handler func(msg string)) error {
	if RabbitMQ == nil || RabbitMQ.Channel == nil {
		if err := NewRabbitMQClient(); err != nil {
			return err
		}
	}

	_, err := r.DeclareQueue(queueName)
	if err != nil {
		return err
	}

	msgs, err := r.Channel.Consume(
		queueName,
		"",    // consumer
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %v", err)
	}

	go func() {
		for d := range msgs {
			handler(string(d.Body))
		}
	}()

	return nil
}

// Close connection gracefully
func (r *RabbitMQClient) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Connection != nil {
		r.Connection.Close()
	}
	fmt.Println("🐇 RabbitMQ client closed")
}

// Get client
func GetRabbitClient() (*RabbitMQClient, error) {
	if RabbitMQ == nil {
		err := NewRabbitMQClient()
		if err != nil {
			return nil, err
		}
		return RabbitMQ, nil
	}
	return RabbitMQ, nil
}
