package controllers

import (
	"net/http"

	"govtech/boilerplate/entity"
	"govtech/boilerplate/src/service"

	"github.com/gin-gonic/gin"
)

type EventController struct {
	EventService *service.EventServiceImpl
}

// NewEventController initializes a controller with the EventService
func NewEventController(eventService *service.EventServiceImpl) *EventController {
	return &EventController{EventService: eventService}
}

// CreateEvent handles POST /events
func (c *EventController) CreateEvent(ctx *gin.Context) {
	var event entity.EventEntity
	if err := ctx.ShouldBindJSON(&event); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.EventService.CreateEvent(ctx, &event, ctx.GetString("user_id")); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, event)
}

// ListEvents handles GET /events
func (c *EventController) ListEvents(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	limit := 20 // or parse from query
	offset := 0 // or parse from query

	events, err := c.EventService.ListEvents(ctx, userID, limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, events)
}

// GetEvent handles GET /events/:id
func (c *EventController) GetEvent(ctx *gin.Context) {
	eventID := ctx.Param("id")
	event, err := c.EventService.GetEvent(ctx, eventID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}

	ctx.JSON(http.StatusOK, event)
}

// UpdateEvent handles PUT /events/:id
func (c *EventController) UpdateEvent(ctx *gin.Context) {
	var event entity.EventEntity
	if err := ctx.ShouldBindJSON(&event); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event.Id = ctx.Param("id")
	if err := c.EventService.UpdateEvent(ctx, &event); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, event)
}

// DeleteEvent handles DELETE /events/:id
func (c *EventController) DeleteEvent(ctx *gin.Context) {
	eventID := ctx.Param("id")
	userID := ctx.GetString("user_id")

	if err := c.EventService.DeleteEvent(ctx, eventID, userID); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"deleted": true})
}
