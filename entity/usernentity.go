package entity

import (
	"time"

	"gorm.io/gorm"
)

type UserEntity struct {
	Id           string `json:"id" gorm:"column:id;primary_key;comment:'id'"`
	Username     string `json:"username" gorm:"column:username;type:varchar(255);comment:'username to login'"`
	FullName     string `json:"full_name" gorm:"column:full_name;type:varchar(255);comment:'full name'"`
	Email        string `json:"email" gorm:"column:email;type:varchar(255);comment:'email address'"`
	PhoneNumber  string `json:"phone_number" gorm:"column:phone_number;type:varchar(255);comment:'phone number'"`
	FCMToken     string `json:"fcm_token" gorm:"column:fcm_token;type:TEXT;comment:'fcm token'"`
	RoleName     string `json:"role_name" gorm:"column:role_name;type:varchar(255);comment:'role name'"`
	Access       bool   `json:"access" gorm:"column:access;type:boolean;comment:'access;"`
	FilterDelete bool   `json:"filter_delete" gorm:"column:filter_delete;type:boolean;comment:'filter delete'"`
	FirstLogin   bool   `json:"first_login" gorm:"column:first_login;type:boolean;comment:'user has not reset temp password'"`
	Token        string `json:"token" gorm:"column:token;type:varchar(255);comment:'JWT token'"`
	ResetToken   string `json:"reset_token" gorm:"column:reset_token;type:varchar(255);comment:'reset token'"`
	ResetExpiry  int64  `json:"reset_expiry" gorm:"column:reset_expiry;comment:'reset expiry'"`
	Password     string `json:"password" gorm:"column:password;type:varchar(255);comment:'password'"`
	CreatedAt    int64  `json:"created_at" gorm:"autoCreateTime:milli;column:created_at;comment:'Created at'"`
	UpdatedAt    int64  `json:"updated_at" gorm:"autoUpdateTime:milli;column:updated_at;comment:'Updated at'"`
}

func (UserEntity) TableName() string {
	return "user"
}

func (c *UserEntity) BeforeCreate(tx *gorm.DB) error {
	c.CreatedAt = time.Now().UnixMilli()
	return nil
}

func (c *UserEntity) BeforeUpdate(tx *gorm.DB) error {
	tx.Statement.SetColumn("updated_at", time.Now().UnixMilli())
	return nil
}
