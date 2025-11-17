package router

import (
	firebaseUtil "govtech/boilerplate/config/firebase"
	kafkaUtil "govtech/boilerplate/config/kafka"
	mqttUtil "govtech/boilerplate/config/mqtt"
	rabbitUtil "govtech/boilerplate/config/rabbitmq"
	redisUtil "govtech/boilerplate/config/redis"
	"govtech/boilerplate/config/toml"
	"govtech/boilerplate/src/controllers"
	"govtech/boilerplate/src/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RouterDeps struct {
	DB            *gorm.DB
	RedisClient   *redisUtil.RedisClient
	KafkaProducer *kafkaUtil.KafkaClient
	RabbitMQ      *rabbitUtil.RabbitMQClient
	MQTTClient    *mqttUtil.MQTTClient
	Firebase      *firebaseUtil.FirebaseClient
}

func InitRouter(r *gin.Engine, deps *RouterDeps) {
	r.GET("/health", controllers.UtilCtrl.HealthCheck(deps.DB, deps.RedisClient))
	r.GET("/ready", controllers.UtilCtrl.ReadinessCheck(deps.DB, deps.RedisClient))
	v1 := r.Group("/api/v1")

	auth := v1.Group("/auth")

	authHandler := controllers.NewAuthController(deps.DB, deps.RedisClient)
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.RefreshToken)

	protected := v1.Group("")

	protected.Use(AuthRequired(deps.RedisClient, toml.GetConfig().JwtSecret))
	protected.Use(RateLimiter(deps.RedisClient, toml.GetConfig().RateLimit))

	events := protected.Group("/events")
	eventService := service.NewEventService(deps.DB, deps.RedisClient, deps.KafkaProducer, deps.RabbitMQ, deps.MQTTClient, deps.Firebase)
	eventHandler := controllers.NewEventController(eventService)
	events.GET("", RequirePermission("events:read"), eventHandler.ListEvents)
	events.GET("/:id", RequirePermission("events:read"), eventHandler.GetEvent)
	events.POST("", RequirePermission("events:create"), eventHandler.CreateEvent)
	events.PUT("/:id", RequirePermission("events:update"), eventHandler.UpdateEvent)
	events.DELETE("/:id", RequirePermission("events:delete"), eventHandler.DeleteEvent)

	// User management (admin only)
	users := protected.Group("/users")
	users.Use(RequireRole("admin"))
	userHandler := controllers.NewUserController(deps.DB, deps.RedisClient)
	users.GET("", userHandler.List)
	users.GET("/:id", userHandler.Get)
	users.PUT("/:id", userHandler.Update)
	users.DELETE("/:id", userHandler.Delete)

	// Push notification subscription
	notifications := protected.Group("/notifications")
	notifHandler := controllers.NewNotificationController(deps.DB, deps.Firebase, deps.RedisClient)
	notifications.POST("/subscribe", notifHandler.Subscribe)
	notifications.POST("/unsubscribe", notifHandler.Unsubscribe)
}
