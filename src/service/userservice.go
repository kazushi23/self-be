package service

import (
	"context"
	"fmt"
	"govtech/boilerplate/config/mysql"
	redisUtil "govtech/boilerplate/config/redis"
	"govtech/boilerplate/entity"

	"gorm.io/gorm"
)

type UserServiceImpl struct {
	DB    *gorm.DB
	Redis *redisUtil.RedisClient
}

func NewUserService(db *gorm.DB, redis *redisUtil.RedisClient) *UserServiceImpl {
	return &UserServiceImpl{DB: db, Redis: redis}
}

// List users
func (s *UserServiceImpl) ListUsers(ctx context.Context) ([]*entity.UserEntity, error) {
	var users []*entity.UserEntity
	if err := s.DB.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// Get single user
func (s *UserServiceImpl) GetUser(ctx context.Context, userID string) (*entity.UserEntity, error) {
	var user entity.UserEntity
	if err := s.DB.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found")
	}
	return &user, nil
}

func (s *UserServiceImpl) GetUserWithoutContext(userID string) (*entity.UserEntity, error) {
	var user entity.UserEntity
	_db := mysql.GetDB()
	if err := _db.First(&user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found")
	}
	return &user, nil
}

// Update user
func (s *UserServiceImpl) UpdateUser(ctx context.Context, user *entity.UserEntity) error {
	if err := s.DB.WithContext(ctx).Save(user).Error; err != nil {
		return err
	}
	// Optionally, update cache
	return nil
}

// Delete user
func (s *UserServiceImpl) DeleteUser(ctx context.Context, userID string) error {
	if err := s.DB.WithContext(ctx).Where("id = ?", userID).Delete(&entity.UserEntity{}).Error; err != nil {
		return err
	}
	// Optionally, remove cache
	return nil
}
