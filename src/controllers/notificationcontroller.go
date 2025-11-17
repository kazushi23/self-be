package controllers

import (
	"net/http"

	firebaseUtil "govtech/boilerplate/config/firebase"
	redisUtil "govtech/boilerplate/config/redis"

	"govtech/boilerplate/src/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NotificationController struct {
	NotificationService *service.NotificationService
}

func NewNotificationController(db *gorm.DB, firebase *firebaseUtil.FirebaseClient, redis *redisUtil.RedisClient) *NotificationController {
	return &NotificationController{
		NotificationService: service.NewNotificationService(db, firebase, redis),
	}
}

func (c *NotificationController) Subscribe(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	var payload struct {
		FCMToken string `json:"fcm_token"`
	}
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := c.NotificationService.Subscribe(ctx, userID, payload.FCMToken); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"subscribed": true})
}

func (c *NotificationController) Unsubscribe(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	if err := c.NotificationService.Unsubscribe(ctx, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"unsubscribed": true})
}
