package controllers

import (
	"net/http"

	redisUtil "govtech/boilerplate/config/redis"
	"govtech/boilerplate/entity"
	"govtech/boilerplate/src/tools"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthController struct {
	DB    *gorm.DB
	Redis *redisUtil.RedisClient
}

func NewAuthController(db *gorm.DB, redis *redisUtil.RedisClient) *AuthController {
	return &AuthController{DB: db, Redis: redis}
}

func (h *AuthController) Register(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pass, _ := tools.HashPassword(req.Password)
	user := entity.UserEntity{Id: tools.NewUuid(), Email: req.Email, Password: pass}
	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user registered"})
}

func (h *AuthController) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user *entity.UserEntity
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if !tools.VerifyPassword(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	token, _ := tools.GenerateToken(user.Id, user.Email)
	c.JSON(http.StatusOK, gin.H{"token": token, "id": user.Id})
}

func (h *AuthController) RefreshToken(c *gin.Context) {
	// Simple JWT refresh logic
	c.JSON(http.StatusOK, gin.H{"token": "new-jwt-token"})
}
