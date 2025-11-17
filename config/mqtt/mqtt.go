package mqttUtil

import (
	"fmt"
	"govtech/boilerplate/config/toml"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

var MQTT *MQTTClient

type MQTTClient struct {
	Client mqtt.Client
}

// Initialize MQTT client
func NewMQTTClient() error {
	if MQTT != nil {
		return nil
	}

	conf := toml.GetConfig().Mqtt // assume similar structure to Redis/Kafka

	opts := mqtt.NewClientOptions()
	opts.AddBroker(conf.BrokerURL) // e.g., tcp://localhost:1883
	opts.SetClientID(conf.ClientID)
	opts.SetUsername(conf.Username)
	opts.SetPassword(conf.Password)
	opts.SetCleanSession(true)
	opts.SetConnectTimeout(5 * time.Second)
	opts.SetKeepAlive(60 * time.Second)
	opts.SetPingTimeout(2 * time.Second)
	opts.SetAutoReconnect(true)
	opts.SetOnConnectHandler(func(c mqtt.Client) {
		fmt.Println("✅ MQTT connected to broker:", conf.BrokerURL)
	})
	opts.SetConnectionLostHandler(func(c mqtt.Client, err error) {
		fmt.Println("⚠️ MQTT connection lost:", err)
	})

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %v", token.Error())
	}

	MQTT = &MQTTClient{Client: client}
	fmt.Println("MQTT client initialized successfully")
	return nil
}

// Auto-init when package imported
func init() {
	fmt.Println("mqtt init")
	err := NewMQTTClient()
	if err != nil {
		fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!! failed to connect MQTT client:", err)
	}
}

// Publish a message
func (m *MQTTClient) Publish(topic string, payload interface{}) error {
	if MQTT == nil || !MQTT.Client.IsConnected() {
		if err := NewMQTTClient(); err != nil {
			return err
		}
	}

	token := MQTT.Client.Publish(topic, 1, false, payload)
	token.Wait()
	return token.Error()
}

// Subscribe to a topic
func (m *MQTTClient) Subscribe(topic string, handler mqtt.MessageHandler) error {
	if MQTT == nil || !MQTT.Client.IsConnected() {
		if err := NewMQTTClient(); err != nil {
			return err
		}
	}

	token := MQTT.Client.Subscribe(topic, 1, handler)
	token.Wait()
	return token.Error()
}

// Disconnect client
func (m *MQTTClient) Close() {
	if MQTT != nil && MQTT.Client.IsConnected() {
		MQTT.Client.Disconnect(250)
		fmt.Println("MQTT client disconnected")
	}
}

func GetMqttClient() (*MQTTClient, error) {
	if MQTT == nil {
		err := NewMQTTClient()
		if err != nil {
			return nil, err
		}
		return MQTT, nil
	}
	return MQTT, nil
}
