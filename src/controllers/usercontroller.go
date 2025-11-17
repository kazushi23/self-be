package controllers

import (
	"net/http"

	redisUtil "govtech/boilerplate/config/redis"
	"govtech/boilerplate/entity"
	"govtech/boilerplate/src/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserController struct {
	UserService *service.UserServiceImpl
}

func NewUserController(db *gorm.DB, redis *redisUtil.RedisClient) *UserController {
	return &UserController{
		UserService: service.NewUserService(db, redis),
	}
}

func (c *UserController) List(ctx *gin.Context) {
	users, err := c.UserService.ListUsers(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, users)
}

func (c *UserController) Get(ctx *gin.Context) {
	userID := ctx.Param("id")
	user, err := c.UserService.GetUser(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	ctx.JSON(http.StatusOK, user)
}

func (c *UserController) Update(ctx *gin.Context) {
	var user entity.UserEntity
	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.Id = ctx.Param("id")
	if err := c.UserService.UpdateUser(ctx, &user); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, user)
}

func (c *UserController) Delete(ctx *gin.Context) {
	userID := ctx.Param("id")
	if err := c.UserService.DeleteUser(ctx, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"deleted": true})
}
