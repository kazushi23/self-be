package toml

import (
	"fmt"

	"github.com/spf13/viper"
)

type TomlConfig struct {
	AppName     string
	Environment string
	JwtSecret   string
	RateLimit   int
	Log         LogConfig
	Mysql       MysqlConfig
	Redis       RedisConfig
	Kafka       KafkaConfig
	Mqtt        MqttConfig
	RabbitMq    RabbitMqConfig
	Firebase    FirebaseConfig
	Stripe      StripeConfig
	Awss3       Awss3Config
	Cron        CronConfig
	Email       EmailConfig
}

type LogConfig struct {
	Path  string
	Level string
}

type CronConfig struct{}

type MysqlConfig struct {
	Host     string
	User     string
	Password string
	DbName   string
	Port     int64
}

type RedisConfig struct {
	Urls     []string
	Password string
}

type KafkaConfig struct {
	Brokers []string
	Topic   string
}

type MqttConfig struct {
	BrokerURL string
	ClientID  string
	Username  string
	Password  string
}

type RabbitMqConfig struct {
	Host     string
	Username string
	Password string
}

type FirebaseConfig struct {
	CredentialsFile string
}

type StripeConfig struct {
	StripeSecret      string
	StripePublishable string
}

type Awss3Config struct {
	Bucket     string
	Key        string
	Region     string
	AWS_ACCESS string
	AWS_SECRET string
}

type EmailConfig struct {
	Host          string
	Port          int
	Username      string
	Password      string
	From          string
	DefaultOrigin string
}

var c TomlConfig // c is type TomlConfig

func init() {
	//viper is used as a configuration solution for Go Applications
	viper.SetConfigName("config")
	viper.SetConfigType("toml")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		fmt.Println(err)
	}
	viper.Unmarshal(&c) // from low level format to object (json) structure
}

func GetConfig() TomlConfig {
	return c
}
