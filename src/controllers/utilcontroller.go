package controllers

import (
	"net/http"

	redisUtil "govtech/boilerplate/config/redis"

	"github.com/gin-gonic/gin"

	"gorm.io/gorm"
)

type UtilController struct{}

func (u *UtilController) HealthCheck(db *gorm.DB, redis *redisUtil.RedisClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := db.Exec("SELECT 1").Error; err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db unavailable"})
			return
		}
		if err := redis.Ping(c); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "redis unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}

func (u *UtilController) ReadinessCheck(db *gorm.DB, redis *redisUtil.RedisClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Can include additional checks like dependent services (Kafka, RabbitMQ, etc.)
		if err := db.Exec("SELECT 1").Error; err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db not ready"})
			return
		}
		if err := redis.Ping(c); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "redis not ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}
