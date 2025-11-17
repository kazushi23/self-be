package service

import (
	"context"
	"fmt"
	firebaseUtil "govtech/boilerplate/config/firebase"
	redisUtil "govtech/boilerplate/config/redis"
	"govtech/boilerplate/entity"

	"gorm.io/gorm"
)

type NotificationService struct {
	DB       *gorm.DB
	Firebase *firebaseUtil.FirebaseClient
	Redis    *redisUtil.RedisClient
}

func NewNotificationService(db *gorm.DB, firebase *firebaseUtil.FirebaseClient, redis *redisUtil.RedisClient) *NotificationService {
	return &NotificationService{DB: db, Firebase: firebase, Redis: redis}
}

func (s *NotificationService) Subscribe(ctx context.Context, userID, fcmToken string) error {
	// Save/update FCM token in DB
	var user entity.UserEntity
	if err := s.DB.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return fmt.Errorf("user not found")
	}
	user.FCMToken = fcmToken
	return s.DB.WithContext(ctx).Save(&user).Error
}

func (s *NotificationService) Unsubscribe(ctx context.Context, userID string) error {
	var user entity.UserEntity
	if err := s.DB.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return fmt.Errorf("user not found")
	}
	user.FCMToken = ""
	return s.DB.WithContext(ctx).Save(&user).Error
}
