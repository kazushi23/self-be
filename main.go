package main

import (
	"encoding/json"
	"fmt"
	firebaseUtil "govtech/boilerplate/config/firebase"
	kafkaUtil "govtech/boilerplate/config/kafka"
	"govtech/boilerplate/config/log"
	mqttUtil "govtech/boilerplate/config/mqtt"
	"govtech/boilerplate/config/mysql"
	rabbitUtil "govtech/boilerplate/config/rabbitmq"
	redisUtil "govtech/boilerplate/config/redis"
	"govtech/boilerplate/config/toml"
	"govtech/boilerplate/src/router"
	"govtech/boilerplate/src/service"
	"govtech/boilerplate/src/tools"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {

	log.InitLogger(toml.GetConfig().Log.Path, toml.GetConfig().Log.Level)

	// Initialize database with failover support
	database := mysql.GetDB()

	// defer database.Close()

	// Initialize Redis with Sentinel for HA
	redisClient, err := redisUtil.GetRedisClient()
	if err != nil {
		log.Logger.Fatal("Failed to connect to Redis", log.Any("error", err.Error()))
	}
	defer redisClient.Close()

	// Initialize Kafka producer for event streaming
	kafkaProducer, err := kafkaUtil.GetKafkaClient()
	if err != nil {
		log.Logger.Fatal("Failed to connect to Kafka", log.Any("error", err.Error()))
	}
	defer kafkaProducer.Close()

	// Initialize RabbitMQ for task queuing
	rabbitMQ, err := rabbitUtil.GetRabbitClient()
	if err != nil {
		log.Logger.Fatal("Failed to connect to RabbitMQ", log.Any("error", err.Error()))
	}
	defer rabbitMQ.Close()

	// Initialize MQTT for real-time updates
	mqttClient, err := mqttUtil.GetMqttClient()
	if err != nil {
		log.Logger.Fatal("Failed to connect to MQTT", log.Any("error", err.Error()))
	}
	defer mqttClient.Close()

	// Initialize Firebase for push notifications
	firebaseClient, err := firebaseUtil.GetFirebaseClient()
	if err != nil {
		log.Logger.Fatal("Failed to connect to Firebase", log.Any("error", err.Error()))
	}

	// Setup Gin router
	if toml.GetConfig().Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	r.Use(router.CorsMiddleware())

	router.InitRouter(r, &router.RouterDeps{
		DB:            database,
		RedisClient:   redisClient,
		KafkaProducer: kafkaProducer,
		RabbitMQ:      rabbitMQ,
		MQTTClient:    mqttClient,
		Firebase:      firebaseClient,
	})

	queueName := "event_tasks"

	rabbitMQ.Consume(queueName, func(msg string) {
		var task tools.EmailTask
		if err := json.Unmarshal([]byte(msg), &task); err != nil {
			fmt.Println("Invalid message:", err)
			return
		}
		fmt.Println(task)
		user, err := service.IUserService.GetUserWithoutContext(task.Payload.UserId)
		if err != nil {
			return
		}
		if err := tools.SendEmail(task, user); err != nil {
			fmt.Println("Failed to send email:", err)
		} else {
			fmt.Println("✅ Email sent to:", user.Email)
		}
	})

	// Global middleware
	r.Use(gin.Recovery())
	s := &http.Server{
		Addr:           ":8081",
		Handler:        r,
		ReadTimeout:    10 * time.Second, // 5 minutes for reading request
		WriteTimeout:   10 * time.Second, // 5 minutes for writing response
		MaxHeaderBytes: 1 << 20,          // 1 MB header limit (adjust if needed)
	}

	err = s.ListenAndServe()
	if nil != err {
		fmt.Println(err)
	}
}

// blank indetifier ==> _
/*
	if func add() {return 1, 2}
	a, _ := add()
	fmt.Println(a) => 1
	because you are only interested in 1 but not 2
	hence you cannot assign unused variables in Go like a, b := add() and not use b
*/
/*
	&a ==> get address of variable 'a'
	*b ==> use 'b' as a pointer to retrieve value of that memory address
	var a *string ==> value of 'a' is a memory address that has a string value

*/
/*
func main() {
	// assigning a to string value "proteus dt"
	var a string = "proteus dt"
	fmt.Println(a) // return you the value "proteus dt"
	fmt.Println(&a) // returns you a memory addres

	var b *string = &a // b == type pointer with string value (&a)
	fmt.Println(b)  // returns you a memory address
	fmt.Println(*b) // returns you proteus dt
}
*/

/*
// using of pointers
// when we need to update state
// if we dont use pointer and accept u User => the entire user object parsed will get copied

type User struct {
	email string
	name  string
	age   int
}

// *User so we can return nil else we need to return empty initialise User
func getUser() (*User, error) {
	return nil, fmt.Errorf("test")
}

func (u User) UpdateEmail(email string) {
	u.email = email
}

// from above, to add pointer, we can
func UpdateEmailP(u *User, email string) {
	u.email = email
}

// Object before func == user.UpdateEmailWPointer(email)
func (u *User) UpdateEmailWPointer(email string) {
	u.email = email
}

// object before func == user.Email()
func (u User) Email() string {
	return u.email
}

// compare to above
// no Object before func == Email(user)
func Email(user User) string {
	return user.email
}

// with pointer
func EmailWPointer(user *User) string {
	return user.email
}

func main() {
	user := User{
		email: "test@example.com",
		name:  "test",
		age:   20,
	}
	user.UpdateEmail("test2@example.com")
	// printed out as test@example.com, no change
	// no pointer on user, so we cannot update the state
	fmt.Println(user.Email())
	fmt.Println(Email(user))
	fmt.Println(EmailWPointer(&user))

	// now we use pointers
	user.UpdateEmailWPointer("test2@example.com")
	// printed out as test3@example.com
	fmt.Println(user.Email())
	fmt.Println(Email(user))
	fmt.Println(EmailWPointer(&user))

	UpdateEmailP(&user, "test3@example.com")
	// printed out as test3@example.com
	fmt.Println(user.Email())
	fmt.Println(Email(user))
	fmt.Println(EmailWPointer(&user))
}
*/
