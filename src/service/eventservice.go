package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	firebaseUtil "govtech/boilerplate/config/firebase"
	kafkaUtil "govtech/boilerplate/config/kafka"
	mqttUtil "govtech/boilerplate/config/mqtt"
	rabbitUtil "govtech/boilerplate/config/rabbitmq"
	redisUtil "govtech/boilerplate/config/redis"
	"govtech/boilerplate/entity"
	"govtech/boilerplate/src/tools"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EventServiceImpl struct {
	DB       *gorm.DB
	Redis    *redisUtil.RedisClient
	Kafka    *kafkaUtil.KafkaClient
	RabbitMQ *rabbitUtil.RabbitMQClient
	MQTT     *mqttUtil.MQTTClient
	Firebase *firebaseUtil.FirebaseClient
}

// NewEventService initializes EventService with optional clients
func NewEventService(
	db *gorm.DB,
	redis *redisUtil.RedisClient,
	kafka *kafkaUtil.KafkaClient,
	rabbitmq *rabbitUtil.RabbitMQClient,
	mqtt *mqttUtil.MQTTClient,
	firebase *firebaseUtil.FirebaseClient,
) *EventServiceImpl {

	return &EventServiceImpl{
		DB:       db,
		Redis:    redis,
		Kafka:    kafka,
		RabbitMQ: rabbitmq,
		MQTT:     mqtt,
		Firebase: firebase,
	}
}

// getUserFCMToken retrieves a user's FCM token
func (s *EventServiceImpl) getUserFCMToken(ctx context.Context, userID string) string {
	var token string
	query := `SELECT fcm_token FROM user WHERE id = ?`
	s.DB.Raw(query, userID).Scan(&token)
	return token
}

// CreateEvent creates a new event and triggers all integrations
func (s *EventServiceImpl) CreateEvent(ctx context.Context, event *entity.EventEntity, user_id string) error {
	event.Id = tools.NewUuid()
	event.UserId = user_id
	event.CreatedAt = time.Now().UnixMilli()
	event.UpdatedAt = time.Now().UnixMilli()

	// 1. Save to DB
	if err := s.DB.WithContext(ctx).Create(event).Error; err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	// 2. Cache in Redis
	cacheKey := fmt.Sprintf("event:%s", event.Id)
	if data, err := json.Marshal(event); err == nil {
		s.Redis.Set(ctx, cacheKey, data, time.Hour)
	}

	// 3. Async integrations
	go s.publishKafkaEvent(event)
	go s.queueRabbitTask(event)
	go s.publishMQTTUpdate(event)
	go s.sendFirebaseNotification(event)

	return nil
}

// publishKafkaEvent sends event.created message to Kafka
func (s *EventServiceImpl) publishKafkaEvent(event *entity.EventEntity) {
	msg := map[string]interface{}{
		"EventID":   event.Id,
		"EventType": "event.created",
		"UserID":    event.UserId,
		"Timestamp": time.Now(),
		"Data": map[string]interface{}{
			"title":      event.Title,
			"start_time": event.StartTime,
		},
	}
	value, err := json.Marshal(msg)
	if err != nil {
		fmt.Println("Kafka marshal error:", err)
		return
	}
	if err := s.Kafka.Produce(context.Background(), "", []byte(event.Id), value); err != nil {
		fmt.Println("Kafka produce error:", err)
	}
}

// queueRabbitTask sends notification task to RabbitMQ
func (s *EventServiceImpl) queueRabbitTask(event *entity.EventEntity) {
	task := map[string]interface{}{
		"TaskID":    uuid.New().String(),
		"TaskType":  "send_event_notification",
		"CreatedAt": time.Now(),
		"Payload": map[string]interface{}{
			"event_id": event.Id,
			"user_id":  event.UserId,
			"action":   "created",
		},
	}
	body, _ := json.Marshal(task)
	if err := s.RabbitMQ.Publish("event_tasks", string(body)); err != nil {
		fmt.Println("RabbitMQ publish error:", err)
	}
}

// publishMQTTUpdate sends real-time event update via MQTT
func (s *EventServiceImpl) publishMQTTUpdate(event *entity.EventEntity) {
	update := map[string]interface{}{
		"EventID":   event.Id,
		"Action":    "created",
		"Timestamp": time.Now(),
		"Data": map[string]interface{}{
			"title":      event.Title,
			"start_time": event.StartTime,
		},
	}
	payload, _ := json.Marshal(update)
	topic := fmt.Sprintf("user/%s/events", event.UserId)
	fmt.Println(topic)
	if err := s.MQTT.Publish(topic, payload); err != nil {
		fmt.Println("MQTT publish error:", err)
	}
}

// sendFirebaseNotification sends push notification
func (s *EventServiceImpl) sendFirebaseNotification(event *entity.EventEntity) {
	token := s.getUserFCMToken(context.Background(), event.UserId)
	if token == "" {
		return
	}
	title := "Event Created"
	body := fmt.Sprintf("Your event '%s' has been created", event.Title)
	data := map[string]string{"event_id": event.Id, "action": "created"}
	if err := s.Firebase.SendPushNotification(context.Background(), token, title, body, data); err != nil {
		fmt.Println("Firebase notification error:", err)
	}
}
func (s *EventServiceImpl) ListEvents(ctx context.Context, userID string, limit, offset int) ([]*entity.EventEntity, error) {
	cacheKey := fmt.Sprintf("events:user:%s:limit:%d:offset:%d", userID, limit, offset)

	// Try to get from cache first
	cached := s.Redis.Get(ctx, cacheKey)
	if cached == nil && cached.Val() != "" {
		var events []*entity.EventEntity
		if json.Unmarshal([]byte(cached.Val()), &events) == nil {
			return events, nil
		}
	}

	// Cache miss – query database
	var events []*entity.EventEntity
	if err := s.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("start_time DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error; err != nil {
		return nil, err
	}

	// Cache result
	if data, err := json.Marshal(events); err == nil {
		s.Redis.Set(ctx, cacheKey, data, time.Hour)
	}

	return events, nil
}

// GetEvent retrieves event with caching
func (s *EventServiceImpl) GetEvent(ctx context.Context, eventID string) (*entity.EventEntity, error) {
	cacheKey := fmt.Sprintf("event:%s", eventID)
	cached := s.Redis.Get(ctx, cacheKey)
	if cached == nil {
		var e entity.EventEntity
		if json.Unmarshal([]byte(cached.Val()), &e) == nil {
			return &e, nil
		}
	}
	var e entity.EventEntity
	if err := s.DB.WithContext(ctx).First(&e, "id = ?", eventID).Error; err != nil {
		return nil, err
	}
	data, _ := json.Marshal(e)
	s.Redis.Set(ctx, cacheKey, data, time.Hour)
	return &e, nil
}

// UpdateEvent updates an event and triggers integrations
func (s *EventServiceImpl) UpdateEvent(ctx context.Context, event *entity.EventEntity) error {
	event.UpdatedAt = time.Now().UnixMilli()
	if err := s.DB.WithContext(ctx).Save(event).Error; err != nil {
		return err
	}
	cacheKey := fmt.Sprintf("event:%s", event.Id)
	s.Redis.Del(ctx, cacheKey)

	go s.publishKafkaUpdate(event)
	go s.publishMQTTUpdate(event)

	return nil
}

func (s *EventServiceImpl) publishKafkaUpdate(event *entity.EventEntity) {
	msg := map[string]interface{}{
		"EventID":   event.Id,
		"EventType": "event.updated",
		"UserID":    event.UserId,
		"Timestamp": time.Now(),
		"Data": map[string]interface{}{
			"title": event.Title,
		},
	}
	value, _ := json.Marshal(msg)
	if err := s.Kafka.Produce(context.Background(), "", []byte(event.Id), value); err != nil {
		fmt.Println("Kafka update error:", err)
	}
}

// DeleteEvent deletes an event
func (s *EventServiceImpl) DeleteEvent(ctx context.Context, eventID, userID string) error {
	if err := s.DB.WithContext(ctx).Where("id = ? AND user_id = ?", eventID, userID).Delete(&entity.EventEntity{}).Error; err != nil {
		return err
	}
	s.Redis.Del(ctx, fmt.Sprintf("event:%s", eventID))

	// Publish deletion
	go func() {
		msg := map[string]interface{}{
			"EventID":   eventID,
			"EventType": "event.deleted",
			"UserID":    userID,
			"Timestamp": time.Now(),
		}
		value, _ := json.Marshal(msg)
		if err := s.Kafka.Produce(context.Background(), "", []byte(eventID), value); err != nil {
			fmt.Println("Kafka delete error:", err)
		}
	}()
	return nil
}
