package entity

import (
	"time"

	"gorm.io/gorm"
)

type EventEntity struct {
	Id          string `json:"id" gorm:"column:id;primary_key;comment:'event id'"`
	UserId      string `json:"user_id" gorm:"column:user_id;type:varchar(255);comment:'owner user id'"`
	Title       string `json:"title" gorm:"column:title;type:varchar(255);comment:'event title'"`
	Description string `json:"description" gorm:"column:description;type:text;comment:'event description'"`
	StartTime   int64  `json:"start_time" gorm:"column:start_time;comment:'event start time in milliseconds'"`
	EndTime     int64  `json:"end_time" gorm:"column:end_time;comment:'event end time in milliseconds'"`
	Location    string `json:"location" gorm:"column:location;type:varchar(255);comment:'event location'"`
	CreatedAt   int64  `json:"created_at" gorm:"autoCreateTime:milli;column:created_at;comment:'Created at'"`
	UpdatedAt   int64  `json:"updated_at" gorm:"autoUpdateTime:milli;column:updated_at;comment:'Updated at'"`
	Deleted     bool   `json:"deleted" gorm:"column:deleted;type:boolean;comment:'soft delete flag'"`
}

func (EventEntity) TableName() string {
	return "event"
}

func (c *EventEntity) BeforeCreate(tx *gorm.DB) error {
	c.CreatedAt = time.Now().UnixMilli()
	return nil
}

func (c *EventEntity) BeforeUpdate(tx *gorm.DB) error {
	tx.Statement.SetColumn("updated_at", time.Now().UnixMilli())
	return nil
}
